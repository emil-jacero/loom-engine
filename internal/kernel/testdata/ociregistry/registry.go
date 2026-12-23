// Package ociregistry holds a registry for tests, which runs in the test
// process, and the login files of docker and podman in temporary folders. It
// serves the read of a manifest as the OCI distribution spec describes it.
// The Go tests of the kernel and of the commands share it. It stands in
// testdata, so no build of loom and no `./...` loads it.
package ociregistry

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

// The media types of the manifests that registries hold.
const (
	ImageManifest  = "application/vnd.oci.image.manifest.v1+json"
	ImageIndex     = "application/vnd.oci.image.index.v1+json"
	DockerManifest = "application/vnd.docker.distribution.manifest.v2+json"
	DockerList     = "application/vnd.docker.distribution.manifest.list.v2+json"
)

// App is a manifest with its digest. The content names no media type, so only
// the registry says it, and it ends with an empty line, which a read must
// keep. The digest is what sha256sum prints for the content. OtherApp is
// another manifest.
const (
	App         = "{\n  \"schemaVersion\": 2,\n  \"config\": {},\n  \"layers\": [],\n  \"annotations\": {\"title\": \"The first app\"}\n}\n\n"
	AppDigest   = "sha256:03d16bccd447b4b47de84b72e28c44e73ea3269a1b2286d24f4d1fa008a02fea"
	OtherApp    = `{"schemaVersion":2,"config":{},"layers":[],"annotations":{"title":"The other app"}}`
	OtherDigest = "sha256:1577715aaf41a632632749467520a6ead1af2580624803a90700b20dd0de2d3c"
)

// Manifest is what a registry holds for one digest.
type Manifest struct{ MediaType, Content string }

// Login is a user name and a password.
type Login struct{ User, Password string }

// Ada is the login of a private registry of a test. It is invented.
var Ada = Login{"ada-login", "ada-password"}

// Forms returns each text that gives the login away: the user name, the
// password, both as an Authorization header holds them, and the token that a
// registry gives for them.
func (l Login) Forms() []string {
	return []string{l.User, l.Password, l.basic(), l.token()}
}

func (l Login) basic() string {
	return base64.StdEncoding.EncodeToString([]byte(l.User + ":" + l.Password))
}

func (l Login) token() string { return "token-of-" + l.User }

// openToken is the token that a registry gives to everyone.
const openToken = "token-of-everyone"

// Registry is a registry for a test. Set the fields before Start, or before
// the first call when a test serves it itself.
type Registry struct {
	// Host is the host and the port. Start sets it.
	Host string
	// Login is the login that a read needs. The zero value makes the
	// registry public.
	Login Login
	// Realm is the address that gives a token. Token makes Start set it to
	// an address of the registry itself. With no realm, the registry takes
	// the login itself (basic).
	Realm string
	Token bool
	// NoLength leaves the length out of each manifest.
	NoLength bool
	// Echo repeats the login of a refused call in the message of the refusal.
	Echo bool
	// Wrong is sent in place of the content of each manifest, under the
	// digest of the right one, when it is not empty.
	Wrong string
	// ContentType is sent in place of the media type of each manifest when it
	// is not nil. An empty slice sends no media type at all.
	ContentType []string
	// Redirect is an address that each read of a manifest is sent to.
	Redirect string
	// Refuse is a status that the registry refuses each call with when it is
	// not 0, whatever login the call holds. Challenge is the header
	// WWW-Authenticate of that answer. An empty one sends no such header.
	Refuse    int
	Challenge string

	mu        sync.Mutex
	manifests map[string]Manifest
	calls     []string
	logins    []string
	server    *httptest.Server
}

// Digest returns the digest of a content.
func Digest(content string) string {
	return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(content)))
}

// Put stores a manifest in the repository under its digest and under the tag,
// and moves the tag when it exists. It returns the digest.
func (r *Registry) Put(repository, tag string, m Manifest) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.manifests == nil {
		r.manifests = map[string]Manifest{}
	}
	digest := Digest(m.Content)
	r.manifests[repository+"@"+digest] = m
	r.manifests[repository+"@"+tag] = m
	return digest
}

// Start serves the registry with http on a port of 127.0.0.1 until the test
// ends, and returns it.
func (r *Registry) Start(t testing.TB) *Registry {
	t.Helper()
	return r.StartOn(t, "127.0.0.1")
}

// StartOn serves the registry with http on a port of this address of the
// computer. It skips the test on a computer that lacks the address.
func (r *Registry) StartOn(t testing.TB, address string) *Registry {
	t.Helper()
	listener, err := net.Listen("tcp", net.JoinHostPort(address, "0"))
	if err != nil {
		t.Skipf("this computer has no address %s: %v", address, err)
	}
	r.server = httptest.NewUnstartedServer(r)
	r.server.Listener.Close()
	r.server.Listener = listener
	r.server.Start()
	t.Cleanup(r.server.Close)
	r.Host = listener.Addr().String()
	if r.Token {
		r.Realm = "http://" + r.Host + "/token"
	}
	return r
}

// Stop ends the server, so nothing answers at its host.
func (r *Registry) Stop() { r.server.Close() }

// Empty removes every manifest.
func (r *Registry) Empty() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.manifests = nil
}

// Calls returns the method and the path of each call so far.
func (r *Registry) Calls() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.calls)
}

// Logins returns each Authorization header that the registry got, and what
// the basic ones hold.
func (r *Registry) Logins() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.logins)
}

// ServeHTTP answers one call.
func (r *Registry) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	user, password, basic := req.BasicAuth()
	header := req.Header.Get("Authorization")
	r.mu.Lock()
	r.calls = append(r.calls, req.Method+" "+req.URL.Path)
	if header != "" {
		r.logins = append(r.logins, header)
	}
	if basic {
		r.logins = append(r.logins, user+":"+password)
	}
	r.mu.Unlock()
	if r.Refuse != 0 {
		if r.Challenge != "" {
			w.Header().Set("WWW-Authenticate", r.Challenge)
		}
		r.refuse(w, r.Refuse, "DENIED", "the read is refused", header, user, password)
		return
	}
	right := r.Login != Login{} && basic && Login{user, password} == r.Login

	if r.Realm != "" && req.URL.Path == "/token" {
		switch {
		case right:
			fmt.Fprintf(w, `{"token":%q}`, r.Login.token())
		case r.Login == Login{}:
			fmt.Fprintf(w, `{"token":%q}`, openToken)
		default:
			r.refuse(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", header, user, password)
		}
		return
	}
	repository, name, isManifest := strings.Cut(strings.TrimPrefix(req.URL.Path, "/v2/"), "/manifests/")
	if r.Realm != "" {
		want := openToken
		if r.Login != (Login{}) {
			want = r.Login.token()
		}
		if header != "Bearer "+want {
			challenge := fmt.Sprintf(`Bearer realm=%q,service="registry"`, r.Realm)
			if isManifest {
				challenge += fmt.Sprintf(`,scope="repository:%s:pull"`, repository)
			}
			w.Header().Set("WWW-Authenticate", challenge)
			r.refuse(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", header, user, password)
			return
		}
	} else if r.Login != (Login{}) && !right {
		w.Header().Set("WWW-Authenticate", `Basic realm="registry"`)
		r.refuse(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", header, user, password)
		return
	}
	switch {
	case req.Method != http.MethodGet && req.Method != http.MethodHead:
		r.refuse(w, http.StatusMethodNotAllowed, "UNSUPPORTED", "only a read is served")
	case req.URL.Path == "/v2/":
		io.WriteString(w, "{}")
	case !isManifest:
		r.refuse(w, http.StatusNotFound, "NOT_FOUND", "no such path")
	case r.Redirect != "":
		http.Redirect(w, req, r.Redirect, http.StatusTemporaryRedirect)
	default:
		r.serveManifest(w, req, repository, name)
	}
}

func (r *Registry) serveManifest(w http.ResponseWriter, req *http.Request, repository, name string) {
	r.mu.Lock()
	m, ok := r.manifests[repository+"@"+name]
	r.mu.Unlock()
	if !ok {
		r.refuse(w, http.StatusNotFound, "MANIFEST_UNKNOWN", "manifest unknown")
		return
	}
	// Real registries hold back a manifest whose media type the call does
	// not take.
	if accept := strings.Join(req.Header.Values("Accept"), ","); !strings.Contains(accept, m.MediaType) && !strings.Contains(accept, "*/*") {
		r.refuse(w, http.StatusNotFound, "MANIFEST_UNKNOWN", "the Accept header of the call does not name "+m.MediaType)
		return
	}
	w.Header().Set("Content-Type", m.MediaType)
	if r.ContentType != nil {
		w.Header()["Content-Type"] = r.ContentType
	}
	w.Header().Set("Docker-Content-Digest", Digest(m.Content))
	content := m.Content
	if r.Wrong != "" {
		content = r.Wrong
	}
	if !r.NoLength {
		w.Header().Set("Content-Length", fmt.Sprint(len(content)))
	}
	if req.Method == http.MethodHead {
		return
	}
	if r.NoLength {
		w.(http.Flusher).Flush() // The header leaves with no length.
	}
	io.WriteString(w, content)
}

// refuse answers with an error in the form of the distribution spec. With
// Echo, its message repeats what the call sent.
func (r *Registry) refuse(w http.ResponseWriter, status int, code, message string, sent ...string) {
	if r.Echo {
		message += ": " + strings.Join(sent, " ")
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"errors":[{"code":%q,"message":%q}]}`, code, message)
}
