package kernel

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	_ "crypto/sha512" // a digest of a manifest can be a SHA-512 one
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"oras.land/oras-go/v2/registry"
	"oras.land/oras-go/v2/registry/remote/auth"
	"oras.land/oras-go/v2/registry/remote/credentials"
	"oras.land/oras-go/v2/registry/remote/errcode"
)

// OCIKind is the storage kind oci. It asks for a manifest itself, through the
// login client of oras-go (ADR 0027), with the logins that docker and podman
// keep, which it only reads.
type OCIKind struct{}

var _ StorageKind = OCIKind{}

// manifestMediaTypes are the manifests that Loom asks for. A registry can hold
// back a manifest whose media type the call does not name.
var manifestMediaTypes = []string{
	"application/vnd.oci.image.manifest.v1+json",
	"application/vnd.oci.image.index.v1+json",
	"application/vnd.docker.distribution.manifest.v2+json",
	"application/vnd.docker.distribution.manifest.list.v2+json",
	"application/vnd.oci.artifact.manifest.v1+json",
}

// mediaTypeName is a media type with no parameter.
var mediaTypeName = regexp.MustCompile(`^[a-z0-9][a-z0-9!#$&^_.+-]{0,126}/[a-z0-9][a-z0-9!#$&^_.+-]{0,126}$`)

// errPlainCall says that a call to another computer would have no encryption.
var errPlainCall = errors.New("the registry sends Loom to an address of another computer without encryption, which Loom does not call")

// errNoManifest says that the registry does not hold what was asked for.
var errNoManifest = errors.New("no manifest")

// Resolve turns the tag or the digest in an OCI source into the digest of a
// manifest, and reads the manifest. The digest of a tag is that of the bytes
// that were read, never one that the registry names.
func (OCIKind) Resolve(ctx context.Context, src Source) (Pointer, error) {
	content, mediaType, err := readManifest(ctx, src.Place, src.Ref)
	digest := src.Ref
	// Only a digest holds a colon.
	what := "digest " + src.Ref
	if !strings.Contains(src.Ref, ":") {
		what = fmt.Sprintf("tag %q", src.Ref)
		digest = fmt.Sprintf("sha256:%x", sha256.Sum256(content))
	}
	switch {
	case errors.Is(err, errNoManifest):
		return Pointer{}, fmt.Errorf("the %s does not exist at %s", what, src.Place)
	case err != nil:
		return Pointer{}, fmt.Errorf("the %s: %w", what, err)
	}
	if err := checkDigest(src.Place, digest, content); err != nil {
		return Pointer{}, err
	}
	return Pointer{Place: src.Place, ContentID: digest, MediaType: mediaType}, nil
}

// Read returns the manifest with this digest.
func (OCIKind) Read(ctx context.Context, place, contentID string) ([]byte, error) {
	// Only a digest is asked for, so a content id is never read as a tag.
	if _, err := (registry.Reference{Reference: contentID}).Digest(); err != nil {
		return nil, fmt.Errorf("%q is no digest of a manifest", contentID)
	}
	content, _, err := readManifest(ctx, place, contentID)
	switch {
	case errors.Is(err, errNoManifest):
		return nil, fmt.Errorf("%s no longer holds the manifest %s", place, contentID)
	case err != nil:
		return nil, err
	}
	if err := checkDigest(place, contentID, content); err != nil {
		return nil, err
	}
	return content, nil
}

// checkDigest checks that the content has this digest.
func checkDigest(place, digest string, content []byte) error {
	d, err := registry.Reference{Reference: digest}.Digest()
	if err != nil || d.Algorithm().FromBytes(content) != d {
		return fmt.Errorf("the content at %s does not match the digest %s", place, digest)
	}
	return nil
}

// readManifest asks the registry of the place for the manifest of a tag or a
// digest. It returns at most MaxRecord bytes and the media type that the
// registry names. An error names the place. It holds no text that the
// registry sent, because such a text can repeat a login.
func readManifest(ctx context.Context, place, ref string) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(ctx, ReadTimeout)
	defer cancel()
	name, repository, _ := strings.Cut(place, "/")
	// Docker Hub serves its repositories at another name than docker.io.
	host := registry.Reference{Registry: name}.Host()
	// A registry on this computer is read with http, and every other one with
	// https.
	address := url.URL{Scheme: "https", Host: host, Path: "/v2/" + repository + "/manifests/" + ref}
	if thisComputer(address.Hostname()) {
		address.Scheme = "http"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return nil, "", fmt.Errorf("cannot read %s: the address of the registry cannot be read", place)
	}
	req.Header.Set("Accept", strings.Join(manifestMediaTypes, ", "))
	logins := &ociLogins{host: host, place: place}
	client := &auth.Client{
		Client:     &http.Client{Transport: newGuardedTransport()},
		Header:     http.Header{"User-Agent": {"loom"}},
		Credential: logins.credential,
	}
	resp, err := client.Do(req)
	if ctx.Err() == context.DeadlineExceeded {
		return nil, "", fmt.Errorf("cannot read %s: the time of %s is over", place, ReadTimeout)
	}
	if err != nil {
		var refused *errcode.ErrorResponse
		switch {
		case errors.Is(err, errPlainCall):
			return nil, "", fmt.Errorf("cannot read %s: %w", place, errPlainCall)
		case errors.Is(err, auth.ErrBasicCredentialNotFound):
			return nil, "", logins.needed(ctx)
		case errors.As(err, &refused):
			if refused.StatusCode == http.StatusUnauthorized || refused.StatusCode == http.StatusForbidden {
				return nil, "", logins.needed(ctx)
			}
			return nil, "", fmt.Errorf("cannot read %s: the address for tokens of the registry answered with the status %s", place, status(refused.StatusCode))
		}
		return nil, "", fmt.Errorf("cannot read %s: %s", place, cause(err))
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, "", errNoManifest
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, "", logins.needed(ctx)
	default:
		return nil, "", fmt.Errorf("cannot read %s: the registry answered with the status %s", place, status(resp.StatusCode))
	}
	tooLarge := fmt.Errorf("cannot read %s: the manifest has more than %d MiB, which is the limit", place, MaxRecord>>20)
	if resp.ContentLength > MaxRecord {
		return nil, "", tooLarge
	}
	// A registry can leave out the length, so the read has a limit of its own.
	content, err := io.ReadAll(io.LimitReader(resp.Body, MaxRecord+1))
	switch {
	case ctx.Err() == context.DeadlineExceeded:
		return nil, "", fmt.Errorf("cannot read %s: the time of %s is over", place, ReadTimeout)
	case err != nil:
		return nil, "", fmt.Errorf("cannot read %s: the answer of the registry broke off", place)
	case len(content) > MaxRecord:
		return nil, "", tooLarge
	}
	mediaType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || !mediaTypeName.MatchString(mediaType) {
		mediaType = "application/octet-stream"
	}
	return content, mediaType, nil
}

// status is a status code with the standard text for it, not the text that
// the server sent.
func status(code int) string {
	return strings.TrimSpace(fmt.Sprintf("%d %s", code, http.StatusText(code)))
}

// cause says why a call failed, with only the texts of this computer.
func cause(err error) string {
	var dns *net.DNSError
	var system *os.SyscallError
	var certificate *tls.CertificateVerificationError
	switch {
	case errors.As(err, &dns):
		return "the registry cannot be reached: " + dns.Err
	case errors.As(err, &system):
		return "the registry cannot be reached: " + system.Error()
	case errors.As(err, &certificate):
		return "the registry cannot be reached: its certificate is not trusted"
	}
	return "the registry cannot be reached, or it gave an answer that Loom cannot use"
}

// thisComputer says whether a host is one that Loom calls without encryption.
func thisComputer(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// guardedTransport is the transport of every call for a manifest: the manifest
// itself, a redirect and the address for tokens that a registry names. It
// refuses a call without encryption to another computer, so no login leaves
// this computer in clear text.
type guardedTransport struct {
	encrypted http.RoundTripper
	// plain uses no proxy, which could be another computer.
	plain http.RoundTripper
}

func newGuardedTransport() guardedTransport {
	plain := http.DefaultTransport.(*http.Transport).Clone()
	plain.Proxy = nil
	return guardedTransport{encrypted: http.DefaultTransport, plain: plain}
}

func (t guardedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	switch {
	case req.URL.Scheme == "https":
		return t.encrypted.RoundTrip(req)
	case req.URL.Scheme == "http" && thisComputer(req.URL.Hostname()):
		return t.plain.RoundTrip(req)
	}
	if req.Body != nil {
		req.Body.Close()
	}
	return nil, errPlainCall
}

// ociLogins finds the login for one read of a repository.
type ociLogins struct {
	// host is the name at which the registry is called.
	host string
	// place is the registry and the repository of the source.
	place string
	// asked says that the files were read for the registry.
	asked bool
	// sent says that the library got a login from a file, to send it.
	sent bool
	// unread are the login files that could not be read.
	unread []string
}

// credential gives the library the login to send to the registry.
func (l *ociLogins) credential(ctx context.Context, _ string) (auth.Credential, error) {
	login := l.find(ctx)
	l.sent = l.sent || login != auth.EmptyCredential
	return login, nil
}

// find returns the login of the first file that holds one that fits the
// source. A file that cannot be read, or not in full, is noted, and the login
// that it gives is used all the same. The errors of the library are not passed
// on, because they can hold a part of a login.
func (l *ociLogins) find(ctx context.Context) auth.Credential {
	l.asked = true
	for _, file := range loginFiles() {
		login, err := l.fromFile(ctx, file)
		if err != nil {
			l.unread = append(l.unread, file)
		}
		if login != auth.EmptyCredential {
			return login
		}
	}
	return auth.EmptyCredential
}

// loginFile is the part of a login file that says what the library can be
// asked for.
type loginFile struct {
	Auths       map[string]json.RawMessage `json:"auths"`
	CredsStore  string                     `json:"credsStore"`
	CredHelpers map[string]string          `json:"credHelpers"`
}

// fromFile returns the login of one file for the source, as choose picks it.
// An empty one says that the file holds none, or that the entry which decides
// is empty. An error says that the file could not be read in full: a login can
// come with it, when a helper for every registry cannot be asked and an entry
// of the file decides.
func (l *ociLogins) fromFile(ctx context.Context, path string) (auth.Credential, error) {
	// The store reads the helpers too, and entries reads the file only.
	store, err := credentials.NewStore(path, credentials.StoreOptions{})
	if err != nil {
		return auth.EmptyCredential, err
	}
	entries, err := credentials.NewFileStore(path)
	if err != nil {
		return auth.EmptyCredential, err
	}
	var file loginFile
	text, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return auth.EmptyCredential, err
	default:
		// As the library does, only the first value of the file is read, and
		// an empty file holds nothing.
		if err := json.NewDecoder(bytes.NewReader(text)).Decode(&file); err != nil && err != io.EOF {
			return auth.EmptyCredential, err
		}
	}
	var unasked error
	for _, q := range l.choose(file, store, entries) {
		login, err := q.store.Get(ctx, q.key)
		switch {
		case err != nil && q.goOn:
			unasked = err
		case err != nil:
			return auth.EmptyCredential, err
		case login != auth.EmptyCredential:
			return login, unasked
		}
	}
	return auth.EmptyCredential, unasked
}

// oldDockerHub is the key under which docker keeps the login of Docker Hub.
const oldDockerHub = "https://index.docker.io/v1/"

// loginQuestion is a key of a login file and the store that is asked for it.
type loginQuestion struct {
	store credentials.Store
	key   string
	// goOn says that the next question follows when this one cannot be
	// answered.
	goOn bool
}

// choose says what to ask of one login file for the source, in order. The
// first login that a question gives counts. A credential helper that the file
// names for the registry is asked alone. Else the entry for the repository, or
// for a path above it, decides, also when it is empty. Else a helper for every
// registry is asked, and when it gives no login, the entry of the whole
// registry decides, also when it is empty. The older names of the registry
// count only when the file holds none of these, and one of them decides too:
// the first that the file holds, also when it is empty. A helper is never asked
// for a path.
//
// For a key that the file does not hold, the library takes any login of the
// same host, such as one for another path. So entries is asked only for a key
// that the file holds.
//
// The entries are chosen as podman chooses them (man containers-auth.json).
// Where docker differs, Loom does as docker does: the helper for every registry
// is asked for the whole registry, also beside an entry for it, for Docker Hub
// under docker.io and then under its old key, unless the file names another
// helper for that key. When the file holds nothing under docker.io, a helper
// for that old key is asked alone, before the helper for every registry and the
// entries under older names.
func (l *ociLogins) choose(file loginFile, store, entries credentials.Store) []loginQuestion {
	name, repository, _ := strings.Cut(l.place, "/")
	hub := false
	switch l.host {
	case "docker.io", "index.docker.io", "registry-1.docker.io":
		// The files of docker and of podman name Docker Hub so.
		name, hub = "docker.io", true
	}
	if file.CredHelpers[name] != "" {
		return []loginQuestion{{store: store, key: name}}
	}
	for key := name + "/" + repository; key != name; key = key[:strings.LastIndex(key, "/")] {
		if _, held := file.Auths[key]; held {
			return []loginQuestion{{store: entries, key: key}}
		}
	}
	old := file.CredHelpers[oldDockerHub]
	if _, held := file.Auths[name]; hub && !held && old != "" {
		return []loginQuestion{{store: store, key: oldDockerHub}}
	}
	var questions []loginQuestion
	if file.CredsStore != "" {
		questions = append(questions, loginQuestion{store: store, key: name, goOn: true})
		if hub && (old == "" || old == file.CredsStore) {
			questions = append(questions, loginQuestion{store: store, key: oldDockerHub, goOn: true})
		}
	}
	if _, held := file.Auths[name]; held {
		return append(questions, loginQuestion{store: entries, key: name})
	}
	// Old files of docker name a whole registry with a scheme.
	var older []string
	hosts := []string{l.host}
	if hub {
		older = []string{oldDockerHub, "index.docker.io", "registry-1.docker.io"}
		hosts = []string{"docker.io", "index.docker.io", "registry-1.docker.io"}
	}
	for _, key := range slices.Sorted(maps.Keys(file.Auths)) {
		if slices.ContainsFunc(hosts, func(host string) bool { return oldKey(key, host) }) {
			older = append(older, key)
		}
	}
	for _, key := range older {
		if _, held := file.Auths[key]; held {
			return append(questions, loginQuestion{store: entries, key: key})
		}
	}
	return questions
}

// oldKey says whether a key of a login file is an address of the whole
// registry at this host: with a scheme, and with no path but that of the
// registry service.
func oldKey(key, host string) bool {
	address, err := url.Parse(key)
	if err != nil || (address.Scheme != "https" && address.Scheme != "http") || address.Host != host {
		return false
	}
	switch strings.Trim(address.Path, "/") {
	case "", "v1", "v2":
		return true
	}
	return false
}

// needed says that the registry refused the read. The library reads no file
// for a registry that asks for no login in a way that it knows, so the files
// are read here then, to say what they hold. No login of them is sent.
func (l *ociLogins) needed(ctx context.Context) error {
	held := !l.asked && l.find(ctx) != auth.EmptyCredential
	said := "needs a login, and the files of docker and podman hold none for this repository"
	switch {
	case l.sent:
		said = "refuses the login that docker or podman keeps for it"
	case held:
		said = "refuses the read, and asks for no login that Loom can send"
	}
	if len(l.unread) > 0 {
		said += "; Loom could not read a login from " + strings.Join(slices.Compact(slices.Sorted(slices.Values(l.unread))), " and ")
	}
	name, _, _ := strings.Cut(l.place, "/")
	return fmt.Errorf("cannot read %s: the registry %s %s", l.place, name, said)
}

// loginFiles are the login files of docker and podman, in the order in which
// Loom reads them: the file of docker, and then REGISTRY_AUTH_FILE, or else
// the files of podman in the runtime folder and in the config folder.
func loginFiles() []string {
	var files []string
	home := os.Getenv("HOME")
	// add keeps a path under a folder that is known.
	add := func(folder string, parts ...string) {
		if folder != "" {
			files = append(files, filepath.Join(append([]string{folder}, parts...)...))
		}
	}
	under := func(parts ...string) string {
		if home == "" {
			return ""
		}
		return filepath.Join(append([]string{home}, parts...)...)
	}
	add(cmp.Or(os.Getenv("DOCKER_CONFIG"), under(".docker")), "config.json")
	if file := os.Getenv("REGISTRY_AUTH_FILE"); file != "" {
		return append(files, file)
	}
	add(os.Getenv("XDG_RUNTIME_DIR"), "containers", "auth.json")
	add(cmp.Or(os.Getenv("XDG_CONFIG_HOME"), under(".config")), "containers", "auth.json")
	return files
}

// parseOCI reads the part of an OCI source after oci://. The place is the
// registry and the repository, and the name is a tag or a digest. No error
// holds a part of the text.
func parseOCI(rest string) (place, ref string, err error) {
	host, path, _ := strings.Cut(rest, "/")
	repository, ref, byDigest := strings.Cut(path, "@")
	if !byDigest {
		repository, ref, _ = strings.Cut(path, ":")
	}
	name := registry.Reference{Registry: host, Repository: repository, Reference: ref}
	switch {
	case name.ValidateRegistry() != nil:
		return "", "", errors.New("the OCI source names no registry: give oci://<registry>/<repository>:<tag>")
	case byDigest && strings.Contains(repository, ":"):
		return "", "", errors.New("the OCI source names a tag and a digest: give one of the two")
	case name.ValidateRepository() != nil:
		return "", "", errors.New("the OCI source names no repository that a registry can hold: give oci://<registry>/<repository>:<tag>")
	case ref == "":
		return "", "", errors.New("the OCI source names nothing to read: a tag or a digest is missing")
	case byDigest && name.ValidateReferenceAsDigest() != nil:
		return "", "", errors.New("the text after the @ of the OCI source is no digest, such as sha256: and 64 hex digits")
	case !byDigest && name.ValidateReferenceAsTag() != nil:
		return "", "", errors.New("the tag of the OCI source is no tag that a registry can hold")
	}
	return host + "/" + repository, ref, nil
}
