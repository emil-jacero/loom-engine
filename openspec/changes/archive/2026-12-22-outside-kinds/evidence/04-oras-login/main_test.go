package main

// The same check as 03-registry-login, with oras-go: a login that docker
// stored, a reply with no Content-Length, and a token address on another host.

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

	"oras.land/oras-go/v2/registry/remote"
	"oras.land/oras-go/v2/registry/remote/auth"
	"oras.land/oras-go/v2/registry/remote/credentials"
	"oras.land/oras-go/v2/registry/remote/retry"
)

var raw = []byte(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.manifest.v1+json","artifactType":"application/x.test","layers":[]}`)

func registry(t *testing.T, challenge string, length bool) string {
	d := fmt.Sprintf("sha256:%x", sha256.Sum256(raw))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, _ := r.BasicAuth(); u != "me" || p != "secret" {
			w.Header().Set("WWW-Authenticate", challenge)
			w.WriteHeader(401)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.oci.image.manifest.v1+json")
		w.Header().Set("Docker-Content-Digest", d)
		if !length {
			w.(http.Flusher).Flush() // chunked: no Content-Length
		} else {
			w.Header().Set("Content-Length", fmt.Sprint(len(raw)))
		}
		if r.Method == "GET" {
			w.Write(raw)
		}
	}))
	t.Cleanup(ts.Close)
	return strings.TrimPrefix(ts.URL, "http://")
}

func read(t *testing.T, host string, login bool) (string, error) {
	dir := t.TempDir()
	if login {
		a := base64.StdEncoding.EncodeToString([]byte("me:secret"))
		os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"auths":{"`+host+`":{"auth":"`+a+`"}}}`), 0o600)
	}
	t.Setenv("DOCKER_CONFIG", dir)
	store, err := credentials.NewStoreFromDocker(credentials.StoreOptions{})
	if err != nil {
		return "", err
	}
	repo, err := remote.NewRepository(host + "/a/b")
	if err != nil {
		return "", err
	}
	repo.PlainHTTP = true
	repo.Client = &auth.Client{Client: retry.DefaultClient, Credential: credentials.Credential(store)}
	desc, rc, err := repo.FetchReference(context.Background(), "v1")
	if err != nil {
		return "", err
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if string(b) != string(raw) {
		t.Error("other bytes")
	}
	return string(desc.Digest), err
}

func TestLogin(t *testing.T) {
	h := registry(t, `Basic realm="x"`, true)
	_, err := read(t, h, false)
	t.Logf("no login: %v", err)
	if err == nil {
		t.Error("read with no login")
	}
	d, err := read(t, h, true)
	t.Logf("login: %s %v", d, err)
	if err != nil {
		t.Error("login not used")
	}
}

func TestNoLength(t *testing.T) {
	d, err := read(t, registry(t, `Basic realm="x"`, false), true)
	t.Logf("no Content-Length: %q %v", d, err)
}

func TestTokenHost(t *testing.T) {
	var got string
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Authorization")
		w.WriteHeader(401)
	}))
	defer other.Close()
	_, err := read(t, registry(t, `Bearer realm="`+other.URL+`/token",service="s"`, true), true)
	t.Logf("token address on another host got a login: %v (%v)", got != "", err)
}
