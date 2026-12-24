package view

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// outsideTime is how long one call to the outside may take.
const outsideTime = 2 * time.Minute

// outsideRequest is the JSON object of POST /api/outside-calls: who asks, what
// the person allowed, and the call.
type outsideRequest struct {
	Actor      *kernel.Actor     `json:"actor"`
	Grants     []kernel.Grant    `json:"grants"`
	Method     string            `json:"method"`
	URL        string            `json:"url"` // of a read with no key, in place of Connection and Path
	Connection string            `json:"connection"`
	Path       string            `json:"path"`
	Headers    map[string]string `json:"headers"`
	Body       *string           `json:"body"`
	BodyBase64 *string           `json:"body_base64"`
	KeepReply  *bool             `json:"keep_reply"` // true when it is left out
}

// call checks the request and gives what the gateway needs.
func (req outsideRequest) call() (kernel.CallRequest, error) {
	none := kernel.CallRequest{}
	if req.Actor == nil {
		return none, errors.New("a call to the outside names its actor")
	}
	if err := req.Actor.CheckOutside(); err != nil {
		return none, fmt.Errorf("actor: %w", err)
	}
	if kind := req.Actor.Kind; req.Actor.For == nil && (kind == kernel.ActorAutomation || kind == kernel.ActorLiveData) {
		return none, fmt.Errorf("actor: one of the kind %s names in for the person that it acts for", kind)
	}
	names := req.Actor.Name
	if by := req.Actor.For; by != nil {
		if by.Kind != kernel.ActorPerson {
			return none, fmt.Errorf("actor: it acts for a person, and in for stands one of the kind %s", by.Kind)
		}
		names += by.Name
	}
	if strings.ContainsFunc(names, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) }) {
		return none, errors.New("actor: a name holds a line break or another control character")
	}
	out := kernel.CallRequest{Connection: req.Connection, Method: req.Method, Path: req.Path, URL: req.URL, Header: http.Header{},
		DropReply: req.KeepReply != nil && !*req.KeepReply}
	for name, value := range req.Headers {
		out.Header.Set(name, value)
	}
	switch {
	case req.Body != nil && req.BodyBase64 != nil:
		return none, errors.New("a call has a body or a body_base64, and not both")
	case req.Body != nil:
		out.Body = []byte(*req.Body)
	case req.BodyBase64 != nil:
		body, err := base64.StdEncoding.DecodeString(*req.BodyBase64)
		if err != nil {
			return none, errors.New("body_base64 cannot be read as base64")
		}
		out.Body = body
	}
	return out, nil
}

// outsideReply is the answer to a call that the service answered. Status is
// that of the service. Exactly one of Body and BodyBase64 is there.
type outsideReply struct {
	Call       string            `json:"call"`
	Outcome    string            `json:"outcome"`
	Status     int               `json:"status"`
	Headers    map[string]string `json:"headers"`
	Body       *string           `json:"body,omitempty"`
	BodyBase64 *string           `json:"body_base64,omitempty"`
}

// callOutside makes one call to the outside for a program that is no step:
// POST /api/outside-calls. It goes through the gateway, by the rules of the
// call of a step. The program names the actor and the grants, and Loom takes
// its word for both, as it does for who starts a run.
//
// A browser is refused, also with a page of Loom itself: it sends an Origin
// or a Sec-Fetch-Site, and a program sends neither. Such a page could
// otherwise act outside with the keys of the person.
//
// The answer is 200 when the service answered, whatever it said. A refused
// call gets 403 and one with no whole reply 502, both with the id of the
// entry in the journal. 400 is for a request that is no call yet.
func (s Server) callOutside(w http.ResponseWriter, r *http.Request) {
	if s.Outside == nil {
		refuse(w, "this viewer makes no call to the outside", http.StatusNotImplemented)
		return
	}
	if r.Header.Get("Origin") != "" || r.Header.Get("Sec-Fetch-Site") != "" {
		refuse(w, "forbidden: a web page makes no call to the outside, only a program does", http.StatusForbidden)
		return
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		refuse(w, "the body of a call to the outside is a JSON object, sent as application/json", http.StatusBadRequest)
		return
	}
	var req *outsideRequest // a pointer, so that null is seen and refused
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, contentLimit))
	dec.DisallowUnknownFields()
	err := dec.Decode(&req)
	if err == nil && req == nil {
		err = errors.New("null")
	}
	if err != nil {
		refuse(w, "the body of a call to the outside is not a JSON object of its fields: "+err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := dec.Token(); err != io.EOF {
		refuse(w, "the body of a call to the outside holds more than one JSON object", http.StatusBadRequest)
		return
	}
	call, err := req.call()
	if err != nil {
		refuse(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), outsideTime)
	defer cancel()
	reply, err := s.Outside(ctx, *req.Actor, req.Grants, call)
	var refused *kernel.RefusedCall
	var broken *kernel.BrokenCall
	switch {
	case errors.Is(err, kernel.ErrBadCall):
		refuse(w, err.Error(), http.StatusBadRequest)
	case errors.As(err, &refused):
		refuseCall(w, http.StatusForbidden, reply.Call, kernel.OutsideRefused, err)
	case errors.As(err, &broken):
		refuseCall(w, http.StatusBadGateway, reply.Call, broken.Outcome, err)
	case err != nil:
		refuse(w, err.Error(), http.StatusInternalServerError)
	default:
		writeJSON(w, replyOf(reply))
	}
}

// refuseCall answers an error of a call that the journal holds.
func refuseCall(w http.ResponseWriter, status int, call, outcome string, err error) {
	writeStatus(w, status, map[string]string{"error": err.Error(), "call": call, "outcome": outcome})
}

func replyOf(reply kernel.CallReply) outsideReply {
	out := outsideReply{Call: reply.Call, Outcome: kernel.OutsidePassed, Status: reply.Status, Headers: map[string]string{}}
	for name, values := range reply.Header {
		out.Headers[name] = strings.Join(values, ", ")
	}
	text := string(reply.Body)
	if utf8.ValidString(text) {
		out.Body = &text
	} else {
		text = base64.StdEncoding.EncodeToString(reply.Body)
		out.BodyBase64 = &text
	}
	return out
}
