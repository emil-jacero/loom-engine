// Reads the manifest of an OCI artifact with the standard library only,
// with the anonymous token flow, and checks the bytes against the digest.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

var param = regexp.MustCompile(`(\w+)="([^"]*)"`)
var client = &http.Client{Timeout: 30 * time.Second}

const accept = "application/vnd.oci.image.manifest.v1+json, application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.docker.distribution.manifest.list.v2+json"

func get(u, token string) (*http.Response, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return client.Do(req)
}

func manifest(host, repo, ref string) ([]byte, string, error) {
	u := "https://" + host + "/v2/" + repo + "/manifests/" + ref
	resp, err := get(u, "")
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode == 401 {
		resp.Body.Close()
		p := map[string]string{}
		for _, m := range param.FindAllStringSubmatch(resp.Header.Get("WWW-Authenticate"), -1) {
			p[m[1]] = m[2]
		}
		q := url.Values{"service": {p["service"]}, "scope": {"repository:" + repo + ":pull"}}
		tr, err := client.Get(p["realm"] + "?" + q.Encode())
		if err != nil {
			return nil, "", err
		}
		var t struct{ Token, Access_token string }
		json.NewDecoder(tr.Body).Decode(&t)
		tr.Body.Close()
		if t.Token == "" {
			t.Token = t.Access_token
		}
		if resp, err = get(u, t.Token); err != nil {
			return nil, "", err
		}
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != 200 {
		return nil, "", fmt.Errorf("%s: %s %.150s", u, resp.Status, b)
	}
	return b, resp.Header.Get("Content-Type"), err
}

func main() {
	for _, a := range os.Args[1:] {
		f := strings.SplitN(a, " ", 3)
		s := time.Now()
		b, mt, err := manifest(f[0], f[1], f[2])
		if err != nil {
			fmt.Println(a, "ERR", err)
			continue
		}
		d := fmt.Sprintf("sha256:%x", sha256.Sum256(b))
		var m struct {
			ArtifactType string
			Config       struct{ MediaType string }
			Layers       []struct{ MediaType string; Size int }
			Manifests    []any
		}
		json.Unmarshal(b, &m)
		b2, _, err2 := manifest(f[0], f[1], d)
		fmt.Printf("%s\n  %dms %s %d bytes %s\n  type=%q config=%q layers=%d index=%d\n  again by digest: same=%v err=%v\n", a, time.Since(s).Milliseconds(), mt, len(b), d, m.ArtifactType, m.Config.MediaType, len(m.Layers), len(m.Manifests), string(b) == string(b2), err2)
	}
}
