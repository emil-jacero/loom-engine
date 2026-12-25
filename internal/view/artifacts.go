package view

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// Revision is one revision of an artifact, as the API gives it.
type Revision struct {
	Number    int    `json:"number"`
	Digest    string `json:"digest"`
	MediaType string `json:"media_type"`
	// Size is the number of bytes that Loom keeps. It is left out for a
	// pointer, and when the content is gone.
	Size    *int64       `json:"size,omitempty"`
	Created string       `json:"created"`
	Author  kernel.Actor `json:"author"`
	// Facts are all facts of the revision, those of the kernel too.
	Facts map[string]string `json:"facts"`
}

// revisionOf gives a revision of the store in the form of the API.
func (s Server) revisionOf(v kernel.Revision) (Revision, error) {
	by, err := s.Store.AuthorOf(v)
	if err != nil {
		return Revision{}, err
	}
	return s.revisionBy(v, by), nil
}

func (s Server) revisionBy(v kernel.Revision, by kernel.Actor) Revision {
	r := Revision{Number: v.Number, Digest: v.Digest, MediaType: v.MediaType, Created: v.Time, Author: by, Facts: v.AllFacts()}
	if !v.IsPointer() {
		r.Digest = "sha256:" + v.Digest
		if info, err := os.Stat(s.Store.Artifacts.Path(v.Digest)); err == nil {
			size := info.Size()
			r.Size = &size
		}
	}
	return r
}

// find gives the revisions of the artifact that text names, by its address
// or its name, and the number of the revision that text picks after an @, or
// 0. It answers the refusal itself: 400 for a broken address, and 404 for an
// artifact with no revision.
func (s Server) find(w http.ResponseWriter, text string) (name string, revs []kernel.Revision, number int, ok bool) {
	name, number, err := kernel.ParseArtifactRef(text)
	var zero *kernel.RevisionZeroError
	if errors.As(err, &zero) {
		refuse(w, err.Error(), http.StatusNotFound)
		return "", nil, 0, false
	}
	if err != nil {
		refuse(w, err.Error(), http.StatusBadRequest)
		return "", nil, 0, false
	}
	revs, err = s.Store.Revisions(name)
	if err != nil {
		refuse(w, err.Error(), http.StatusInternalServerError)
		return "", nil, 0, false
	}
	if len(revs) == 0 {
		refuse(w, fmt.Sprintf("there is no artifact %s", kernel.Address(name)), http.StatusNotFound)
		return "", nil, 0, false
	}
	return name, revs, number, true
}

// artifactFacts answers what is known of an artifact: its address, its name,
// the kind of its newest revision, its revisions, the oldest first, and for a
// project artifact the number of the one that counts: GET
// /api/artifacts/{address}. The address is one segment of the path, so a
// slash in it is written %2F, and a plain name works in its place.
func (s Server) artifactFacts(w http.ResponseWriter, r *http.Request) {
	name, revs, _, ok := s.find(w, r.PathValue("address"))
	if !ok {
		return
	}
	out := make([]Revision, 0, len(revs))
	for _, v := range revs {
		rev, err := s.revisionOf(v)
		if err != nil {
			refuse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		out = append(out, rev)
	}
	answer := map[string]any{
		"address": kernel.Address(name), "name": name, "kind": revs[len(revs)-1].Kind, "revisions": out,
	}
	if kernel.CheckProjectArtifactName(name) == nil {
		// Which one counts stands in the journals of the runs. When one of them
		// cannot be read, the rest of the answer still holds.
		if newest, found, err := s.Store.NewestThatCounts(name); err == nil {
			answer["counts"] = nil
			if found {
				answer["counts"] = newest.Number
			}
		}
	}
	writeJSON(w, answer)
}

// content answers the bytes of one revision with its media type: GET
// /api/artifacts/{address}/content?revision=N, the newest with no N. It
// answers a part of the bytes to a request with Range. For a pointer the
// bytes are the record that its place holds, as loom artifact show prints it.
//
// The content may be a page that a model wrote, and it comes from the origin
// of the API. So a browser that opens the address runs nothing of it: the
// answer is in a sandbox of its own, and its media type is not guessed.
func (s Server) content(w http.ResponseWriter, r *http.Request) {
	name, revs, number, ok := s.find(w, r.PathValue("address"))
	if !ok {
		return
	}
	if q := r.URL.Query(); q.Has("revision") {
		n, err := strconv.Atoi(q.Get("revision"))
		if err != nil {
			refuse(w, "revision is not a whole number: "+q.Get("revision"), http.StatusBadRequest)
			return
		}
		if n == 0 {
			n = -1 // no artifact has a revision 0, and 0 stands for the newest
		}
		number = n
	}
	if number == 0 {
		number = len(revs)
	}
	if number < 1 || number > len(revs) {
		refuse(w, fmt.Sprintf("%s has no revision %d (the newest is %d)", kernel.Address(name), max(number, 0), len(revs)), http.StatusNotFound)
		return
	}
	v := revs[number-1]
	var body io.ReadSeeker
	if v.IsPointer() {
		if s.Pointer == nil {
			refuse(w, fmt.Sprintf("%s@%d is a pointer (storage kind %s), and this viewer reads none", kernel.Address(name), number, v.StorageKind), http.StatusNotImplemented)
			return
		}
		record, err := s.Pointer(r.Context(), v)
		if err != nil {
			refuse(w, fmt.Sprintf("%s@%d: %v", kernel.Address(name), number, err), http.StatusBadGateway)
			return
		}
		body = bytes.NewReader(record)
	} else {
		f, err := os.Open(s.Store.Artifacts.Path(v.Digest))
		if errors.Is(err, os.ErrNotExist) {
			refuse(w, fmt.Sprintf("the content of %s@%d is not in the store", kernel.Address(name), number), http.StatusNotFound)
			return
		}
		if err != nil {
			refuse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer f.Close()
		body = f
	}
	created, _ := time.Parse(time.RFC3339Nano, v.Time) // no time gives no Last-Modified
	h := w.Header()
	h.Set("Content-Type", v.MediaType)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "sandbox; default-src 'none'")
	h.Set("Cache-Control", "no-cache")
	h.Set("ETag", `"`+v.Digest+`"`)
	http.ServeContent(&refusals{ResponseWriter: w}, r, "", created, body)
}

// contentLimit is the largest content of a revision that a call may carry.
const contentLimit = 32 << 20

// authorHeader names who writes a revision, as the JSON of an actor. The body
// of that call is the content, so the author has no place in it.
const authorHeader = "Loom-Author"

// write adds the next revision of a project artifact: POST
// /api/artifacts/{address}?kind=K&why=W. The body is the content, and
// Content-Type is its media type. The answer is 201 with the address and the
// revision. With no header Loom-Author the person of this computer writes it.
func (s Server) write(w http.ResponseWriter, r *http.Request) {
	name, number, err := kernel.ParseArtifactRef(r.PathValue("address"))
	if err != nil {
		refuse(w, err.Error(), http.StatusBadRequest)
		return
	}
	if number != 0 {
		refuse(w, "a new revision gets its number from Loom: leave out @"+strconv.Itoa(number), http.StatusBadRequest)
		return
	}
	mediaType := r.Header.Get("Content-Type")
	if _, _, err := mime.ParseMediaType(mediaType); err != nil {
		refuse(w, "a new revision says its media type in Content-Type", http.StatusBadRequest)
		return
	}
	by := kernel.LocalPerson
	if text := r.Header.Get(authorHeader); text != "" {
		by = kernel.Actor{}
		err := json.Unmarshal([]byte(text), &by)
		if err == nil {
			err = by.CheckOutside()
		}
		if err != nil {
			refuse(w, authorHeader+": "+err.Error(), http.StatusBadRequest)
			return
		}
	}
	content, err := io.ReadAll(http.MaxBytesReader(w, r.Body, contentLimit))
	var large *http.MaxBytesError
	if errors.As(err, &large) {
		refuse(w, fmt.Sprintf("the content is larger than %d MiB", contentLimit>>20), http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil {
		refuse(w, "the content cannot be read: "+err.Error(), http.StatusBadRequest)
		return
	}
	if len(content) == 0 {
		refuse(w, "the content is empty", http.StatusBadRequest)
		return
	}
	digest, err := s.Store.Artifacts.Put(content)
	if err != nil {
		refuse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	q := r.URL.Query()
	why := strings.TrimSpace(q.Get("why"))
	if why == "" {
		why = "Written over the web API by the " + by.Kind + " " + by.Name + "."
	}
	v, err := s.Store.WriteRevision(kernel.Revision{Artifact: name, Digest: digest, MediaType: mediaType, Kind: q.Get("kind"), Why: why}, by)
	switch {
	case errors.Is(err, kernel.ErrWriteRefused):
		refuse(w, err.Error(), http.StatusBadRequest)
		return
	case errors.Is(err, kernel.ErrWriteConflict):
		refuse(w, err.Error(), http.StatusConflict)
		return
	case err != nil:
		refuse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	rev, err := s.revisionOf(v)
	if err != nil {
		refuse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeStatus(w, http.StatusCreated, map[string]any{"address": kernel.Address(name), "revision": rev})
}
