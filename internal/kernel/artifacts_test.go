package kernel

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

func TestPutStoresOnceUnderTheDigest(t *testing.T) {
	a := Artifacts{Dir: t.TempDir()}
	content := []byte("# Report\n")
	first, err := a.Put(content)
	if err != nil {
		t.Fatal(err)
	}
	second, err := a.Put(content)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(content)
	if want := hex.EncodeToString(sum[:]); first != want || second != want {
		t.Errorf("digests are %s and %s, want %s", first, second, want)
	}
	files, err := os.ReadDir(a.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name() != first {
		t.Errorf("the directory holds %v, want one file named %s", files, first)
	}
	got, err := os.ReadFile(a.Path(first))
	if err != nil || string(got) != string(content) {
		t.Errorf("stored %q (err %v), want %q", got, err, content)
	}
}
