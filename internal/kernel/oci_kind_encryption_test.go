package kernel

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel/testdata/ociregistry"
)

// The tests of the storage kind oci, slice S4 of the change outside-kinds:
// which registries are read with encryption. No test calls another computer.
// Loom runs in a process of its own, with a proxy of the test in its
// environment, because Go reads those variables once for each process. The
// proxy sees the host and the port of each call, and stands in for the
// registries behind the names.

// resolveEnv makes this test program resolve the OCI source that the variable
// holds, print the outcome, and run no test.
const resolveEnv = "LOOM_TEST_RESOLVE_OCI"

func TestMain(m *testing.M) {
	if text := os.Getenv(resolveEnv); text != "" {
		// A call that goes around the proxy finds no name, so it ends here.
		net.DefaultResolver.PreferGo = true
		net.DefaultResolver.Dial = func(context.Context, string, string) (net.Conn, error) {
			return nil, errors.New("this process looks up no name")
		}
		fmt.Println(resolveText(text))
		return
	}
	os.Exit(m.Run())
}

func resolveText(text string) string {
	src, err := ParseSource(text)
	if err != nil {
		return "refused: " + err.Error()
	}
	p, err := OCIKind{}.Resolve(context.Background(), src)
	if err != nil {
		return "refused: " + err.Error()
	}
	return "pointer: " + p.Place + " " + p.ContentID
}

// proxy notes each call and leads an encrypted one to the stand-in for its
// host.
type proxy struct {
	mu        sync.Mutex
	encrypted []string // the host and the port of each encrypted call
	plain     []string // the address of each call with no encryption
	server    *httptest.Server
	hosts     *httptest.Server
	cert      string // the path of the certificate of every stand-in
}

// newProxy starts a proxy with a stand-in for each host, by name.
func newProxy(t *testing.T, hosts map[string]http.Handler) *proxy {
	t.Helper()
	p := &proxy{cert: filepath.Join(t.TempDir(), "cert.pem")}
	p.hosts = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, _, _ := strings.Cut(r.Host, ":")
		if h := hosts[name]; h != nil {
			h.ServeHTTP(w, r)
			return
		}
		http.Error(w, "no stand-in for "+r.Host, http.StatusBadGateway)
	}))
	p.hosts.TLS = &tls.Config{Certificates: []tls.Certificate{certificate(t, p.cert, slices.Collect(maps.Keys(hosts)))}}
	p.hosts.StartTLS()
	t.Cleanup(p.hosts.Close)
	p.server = httptest.NewServer(p)
	t.Cleanup(p.server.Close)
	return p
}

// certificate makes a certificate for these names and writes it to the path.
func certificate(t *testing.T, path string, names []string) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: names,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, IsCA: true, BasicConstraintsValid: true,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func (p *proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	if r.Method == http.MethodConnect {
		p.encrypted = append(p.encrypted, r.Host)
	} else {
		p.plain = append(p.plain, r.URL.String())
	}
	p.mu.Unlock()
	if r.Method != http.MethodConnect {
		http.Error(w, "this proxy takes encrypted calls only", http.StatusBadGateway)
		return
	}
	there, err := net.Dial("tcp", p.hosts.Listener.Addr().String())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer there.Close()
	here, buffered, err := w.(http.Hijacker).Hijack()
	if err != nil {
		return
	}
	defer here.Close()
	io.WriteString(here, "HTTP/1.1 200 OK\r\n\r\n")
	go func() {
		io.Copy(there, buffered)
		there.Close()
	}()
	io.Copy(here, there)
}

// resolve resolves the source in a process of its own whose calls to other
// computers go to the proxy, and returns what it printed.
func (p *proxy) resolve(t *testing.T, source string) string {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program)
	for _, entry := range os.Environ() {
		if name, _, _ := strings.Cut(entry, "="); !strings.HasSuffix(strings.ToLower(name), "_proxy") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, resolveEnv+"="+source,
		"HTTPS_PROXY="+p.server.URL, "HTTP_PROXY="+p.server.URL,
		"SSL_CERT_FILE="+p.cert, "SSL_CERT_DIR="+t.TempDir())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Errorf("the process that resolves %s: %v", source, err)
	}
	return strings.TrimSpace(string(out))
}

func (p *proxy) calls() (encrypted, plain []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.encrypted), slices.Clone(p.plain)
}

func TestOCIKindReadsARegistryOnAnotherComputerWithEncryption(t *testing.T) {
	// Scenario: A registry on another computer is read with encryption
	// Fails when: a registry that is not localhost, 127.0.0.1 or ::1 is called with http, such as one whose name only starts like one of them, or is not read over https
	for _, tc := range []struct{ host, called string }{
		{"registry.example", "registry.example:443"},
		{"registry.example:5000", "registry.example:5000"},
		{"localhost.example", "localhost.example:443"},
		{"localhost.example:5000", "localhost.example:5000"},
		{"127.0.0.1.example", "127.0.0.1.example:443"},
	} {
		t.Run(tc.host, func(t *testing.T) {
			ociregistry.NoLogins(t)
			r := &ociregistry.Registry{}
			r.Put("charts/app", "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.App})
			name, _, _ := strings.Cut(tc.host, ":")
			p := newProxy(t, map[string]http.Handler{name: r})

			got := p.resolve(t, "oci://"+tc.host+"/charts/app:1.2")

			if want := "pointer: " + tc.host + "/charts/app " + ociregistry.AppDigest; got != want {
				t.Errorf("the process printed %q, want %q", got, want)
			}
			encrypted, plain := p.calls()
			if len(plain) != 0 {
				t.Errorf("the calls %q have no encryption", plain)
			}
			if len(encrypted) == 0 || slices.ContainsFunc(encrypted, func(call string) bool { return call != tc.called }) {
				t.Errorf("the encrypted calls went to %q, want only %s", encrypted, tc.called)
			}
		})
	}
}

func TestOCIKindReadsARegistryOnThisComputerWithoutEncryption(t *testing.T) {
	// Scenario: A registry on another computer is read with encryption
	// Fails when: a registry on localhost, 127.0.0.1 or ::1, which speaks no https, is called with https
	for _, tc := range []struct{ name, address string }{
		{"localhost", "127.0.0.1"},
		{"127.0.0.1", "127.0.0.1"},
		{"::1", "::1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ociregistry.NoLogins(t)
			r := &ociregistry.Registry{}
			r.Put("charts/app", "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.App})
			r.StartOn(t, tc.address)
			_, port, err := net.SplitHostPort(r.Host)
			if err != nil {
				t.Fatal(err)
			}
			mustResolveApp(t, net.JoinHostPort(tc.name, port), "1.2")
		})
	}
}

func TestOCIKindSendsNoPlainCallToAnotherLoopbackAddress(t *testing.T) {
	// Scenario: A registry on another computer is read with encryption
	// Fails when: an address outside the list of localhost, 127.0.0.1 and ::1, such as 127.0.0.2, is called with http
	ociregistry.NoLogins(t)
	r := (&ociregistry.Registry{}).StartOn(t, "127.0.0.2")
	r.Put("charts/app", "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.App})
	mustSay(t, ociRefused(t, r.Host, "1.2"), r.Host)
	if calls := r.Calls(); len(calls) != 0 {
		t.Errorf("the registry got the calls %q with no encryption, want none", calls)
	}
}

func TestOCIKindFollowsNoRedirectToAPlainAddress(t *testing.T) {
	// Scenario: A registry on another computer is read with encryption
	// Fails when: a registry on this computer sends the call on to an http address of another computer, and Loom reads the manifest there without encryption
	r := appRegistry(t, &ociregistry.Registry{Redirect: "http://registry.example/v2/charts/app/manifests/1.2"})
	p := newProxy(t, nil)
	if got := p.resolve(t, "oci://"+r.Host+"/charts/app:1.2"); !strings.HasPrefix(got, "refused: ") {
		t.Errorf("the process printed %q, want a refusal", got)
	}
	if len(r.Calls()) == 0 {
		t.Error("the registry got no call, so it sent nothing on")
	}
	if _, plain := p.calls(); len(plain) != 0 {
		t.Errorf("the calls %q have no encryption", plain)
	}
}

// dockerHub is a stand-in for Docker Hub with the manifest App under the tag
// 1.2 of ada/app, which needs the login of Ada. Docker Hub serves its
// manifests at other names than docker.io, and gives a token at a third.
func dockerHub(t *testing.T) (*proxy, *ociregistry.Registry) {
	t.Helper()
	r := &ociregistry.Registry{Login: ociregistry.Ada, Realm: "https://auth.docker.io/token"}
	r.Put("ada/app", "1.2", ociregistry.Manifest{MediaType: ociregistry.ImageManifest, Content: ociregistry.App})
	return newProxy(t, map[string]http.Handler{
		"registry-1.docker.io": r, "index.docker.io": r, "auth.docker.io": r,
	}), r
}

func TestOCIKindReadsDockerHubWithTheLoginOfDocker(t *testing.T) {
	// Scenario: A private registry is read with the login of docker
	// Fails when: docker.io is not read at the address of Docker Hub, or the login that docker keeps for it, under https://index.docker.io/v1/, is not found
	logins := ociregistry.NoLogins(t)
	p, _ := dockerHub(t)
	logins.Write(t, ociregistry.DockerConfig, "https://index.docker.io/v1/", ociregistry.Ada)
	if got, want := p.resolve(t, "oci://docker.io/ada/app:1.2"), "pointer: docker.io/ada/app "+ociregistry.AppDigest; got != want {
		t.Errorf("the process printed %q, want %q", got, want)
	}
}

func TestOCIKindReadsDockerHubWithTheLoginOfPodman(t *testing.T) {
	// Scenario: A private registry is read with the login of podman
	// Fails when: the login that podman keeps for Docker Hub, under docker.io, is not found
	logins := ociregistry.NoLogins(t)
	p, _ := dockerHub(t)
	logins.Write(t, ociregistry.PodmanFile, "docker.io", ociregistry.Ada)
	if got, want := p.resolve(t, "oci://docker.io/ada/app:1.2"), "pointer: docker.io/ada/app "+ociregistry.AppDigest; got != want {
		t.Errorf("the process printed %q, want %q", got, want)
	}
}
