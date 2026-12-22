package main

// Can oras-go read podman's login files, and a manifest whose reply has no
// Content-Length? Its Repository.FetchReference fails on the second, so this
// check asks with the auth client of oras-go and reads the bytes itself.

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oras.land/oras-go/v2/registry/remote/auth"
	"oras.land/oras-go/v2/registry/remote/credentials"
)

var raw = []byte(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.manifest.v1+json","layers":[]}`)

func server(t *testing.T, bearer bool) string {
	var ts *httptest.Server
	ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, _ := r.BasicAuth()
		good := u == "me" && p == "secret"
		if r.URL.Path == "/token" {
			if !good {
				w.WriteHeader(401)
				return
			}
			io.WriteString(w, `{"token":"T"}`)
			return
		}
		if bearer {
			good = r.Header.Get("Authorization") == "Bearer T"
		}
		if !good {
			ch := `Basic realm="x"`
			if bearer {
				ch = `Bearer realm="` + ts.URL + `/token",service="s",scope="repository:a/b:pull"`
			}
			w.Header().Set("WWW-Authenticate", ch)
			w.WriteHeader(401)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.oci.image.manifest.v1+json")
		w.(http.Flusher).Flush() // no Content-Length
		w.Write(raw)
	}))
	t.Cleanup(ts.Close)
	return strings.TrimPrefix(ts.URL, "http://")
}

func file(t *testing.T, key string) string {
	p := filepath.Join(t.TempDir(), "auth.json")
	a := base64.StdEncoding.EncodeToString([]byte("me:secret"))
	os.WriteFile(p, []byte(`{"auths":{"`+key+`":{"auth":"`+a+`"}}}`), 0o600)
	return p
}

func get(t *testing.T, host string, paths ...string) (string, error) {
	var stores []credentials.Store
	for _, p := range paths {
		s, err := credentials.NewStore(p, credentials.StoreOptions{})
		if err != nil {
			return "", err
		}
		stores = append(stores, s)
	}
	c := &auth.Client{Credential: credentials.Credential(credentials.NewStoreWithFallbacks(stores[0], stores[1:]...))}
	ctx := auth.WithScopes(context.Background(), "repository:a/b:pull")
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://"+host+"/v2/a/b/manifests/v1", nil)
	req.Header.Set("Accept", "application/vnd.oci.image.manifest.v1+json")
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20+1))
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("status %s", resp.Status)
	}
	return fmt.Sprintf("sha256:%x", sha256.Sum256(b)), err
}

func TestReads(t *testing.T) {
	want := fmt.Sprintf("sha256:%x", sha256.Sum256(raw))
	missing := filepath.Join(t.TempDir(), "none", "config.json")
	for _, bearer := range []bool{false, true} {
		h := server(t, bearer)
		d, err := get(t, h, missing, file(t, h))
		t.Logf("bearer=%v podman file second, no docker file, no length: %v %v", bearer, d == want, err)
		if d != want {
			t.Error("not read")
		}
		_, err = get(t, h, missing)
		t.Logf("bearer=%v no login: %v", bearer, err)
		if err == nil {
			t.Error("read with no login")
		}
		_, err = get(t, h, file(t, h+"/a"))
		t.Logf("bearer=%v a podman key with a path (%s): %v", bearer, "host/a", err)
	}
	t.Logf("key of Docker Hub: %q, %q", credentials.ServerAddressFromHostname("registry-1.docker.io"), credentials.ServerAddressFromHostname("docker.io"))
	if _, err := os.Stat(missing); err == nil {
		t.Error("the store wrote a file")
	}
}
