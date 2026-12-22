package main

// Does the library read a login that docker stored, and use it for a registry
// that refuses a call with no login? The registry runs in this process.

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cuelabs.dev/go/oci/ociregistry"
	"cuelabs.dev/go/oci/ociregistry/ociauth"
	"cuelabs.dev/go/oci/ociregistry/ociclient"
	"cuelabs.dev/go/oci/ociregistry/ocimem"
	"cuelabs.dev/go/oci/ociregistry/ociserver"
)

func TestLogin(t *testing.T) {
	ctx := context.Background()
	mem := ocimem.New()
	srv := ociserver.New(mem, nil)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, _ := r.BasicAuth(); u != "me" || p != "secret" {
			w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
			w.WriteHeader(401)
			return
		}
		srv.ServeHTTP(w, r)
	}))
	defer ts.Close()
	host := strings.TrimPrefix(ts.URL, "http://")
	raw := []byte(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.manifest.v1+json","artifactType":"application/x.test","config":{"mediaType":"application/vnd.oci.empty.v1+json","digest":"sha256:44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a","size":2},"layers":[]}`)
	cfg := ociregistry.Descriptor{MediaType: "application/vnd.oci.empty.v1+json", Digest: "sha256:44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a", Size: 2}
	if _, err := mem.PushBlob(ctx, "a/b", cfg, strings.NewReader("{}")); err != nil {
		t.Fatal(err)
	}
	want, err := mem.PushManifest(ctx, "a/b", "v1", raw, "application/vnd.oci.image.manifest.v1+json")
	if err != nil {
		t.Fatal(err)
	}
	read := func(dir string) (string, error) {
		c, err := ociauth.LoadWithEnv(nil, []string{"HOME=" + dir, "DOCKER_CONFIG=" + dir})
		if err != nil {
			return "", err
		}
		cl, err := ociclient.New(host, &ociclient.Options{Insecure: true, Transport: ociauth.NewStdTransport(ociauth.StdTransportParams{Config: c})})
		if err != nil {
			return "", err
		}
		r, err := cl.GetTag(ctx, "a/b", "v1")
		if err != nil {
			return "", err
		}
		defer r.Close()
		b, err := io.ReadAll(r)
		if err == nil && string(b) != string(raw) {
			t.Error("other bytes")
		}
		return string(r.Descriptor().Digest), err
	}
	empty, login := t.TempDir(), t.TempDir()
	_, err = read(empty)
	t.Logf("no login: %v", err)
	if err == nil {
		t.Error("read with no login")
	}
	auth := base64.StdEncoding.EncodeToString([]byte("me:secret"))
	os.WriteFile(filepath.Join(login, "config.json"), []byte(`{"auths":{"`+host+`":{"auth":"`+auth+`"}}}`), 0o600)
	d, err := read(login)
	t.Logf("login of docker: %s %v", d, err)
	if err != nil || d != string(want.Digest) {
		t.Error("login not used")
	}
}
