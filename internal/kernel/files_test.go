package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// filesManifest has a step that gives a picture and a step that takes it, and
// a paper that a run starts on.
const filesManifest = `{
  "schema": "loom.workflow/v1", "name": "files", "entry": "draw",
  "steps": {
    "draw": {"kind": "process", "module": "./modules/draw", "takes": [],
      "gives": [{"name": "chart.png", "media_type": "image/png"}, {"name": "clips/*", "media_type": "video/*"}, {"name": "note.md", "media_type": "text/markdown"}],
      "on": {"done": "look"}},
    "look": {"kind": "process", "module": "./modules/look",
      "takes": [{"memory": "paper"}, {"step": "draw", "name": "chart.png"}, {"step": "draw", "name": "clips/*"}, {"step": "draw", "name": "note.md"}],
      "gives": [{"name": "seen", "media_type": "application/json"}], "on": {"done": "deliver"}}
  },
  "memory": {"paper": {"description": "A paper.", "media_type": "application/pdf"}}
}`

// picture is no text: no JSON can hold it as it is.
const picture = "\x89PNG\r\n\x1a\n\x00\xff\xfe secret-pixels"

func entryOf(name, mediaType string) string {
	return `{"name": "` + name + `", "media_type": "` + mediaType + `", "why": "w"}`
}

func filesEnvelope(entries ...string) string {
	return `{"outcome": "done", "output": {}, "artifacts": [` + strings.Join(entries, ", ") + `]}`
}

// folderRunner is a runner whose step draw returns the folder that put fills,
// and whose step look keeps the bundle and the files that it got.
type folderRunner struct {
	envelope string
	put      func(dir string)
	launches int
	bundle   string
	got      map[string]string // by place in the folder files
}

func (f *folderRunner) Launch(_ context.Context, _ string, s Step, raw []byte, folders Folders) ([]byte, error) {
	if s.ID == "draw" {
		f.launches++
		if folders.Return == "" || folders.Files != "" {
			return nil, errors.New("draw gives a file and takes none")
		}
		f.put(folders.Return)
		return []byte(f.envelope), nil
	}
	if folders.Return != "" || folders.Files == "" {
		return nil, errors.New("look takes a file and gives none")
	}
	f.bundle, f.got = string(raw), map[string]string{}
	err := filepath.WalkDir(folders.Files, func(path string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		place, _ := filepath.Rel(folders.Files, path)
		f.got[filepath.ToSlash(place)] = string(content)
		return err
	})
	return []byte(`{"outcome": "done", "output": {"seen": 1}}`), err
}

// puts returns a function that writes files into a folder, by place.
func puts(t *testing.T, files map[string]string) func(string) {
	return func(dir string) {
		t.Helper()
		for name, content := range files {
			path := filepath.Join(dir, name)
			if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(content), 0o644)); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func filesHarness(t *testing.T, manifest string, r *folderRunner) *harness {
	h := newHarness(t, topology(t, manifest), nil)
	h.kernel.Runner = r
	return h
}

func (h *harness) journalText(id string) string {
	h.t.Helper()
	entries, err := h.store.Journal(id)
	if err != nil {
		h.t.Fatal(err)
	}
	var all strings.Builder
	for _, e := range entries {
		all.Write(e.Attrs)
		all.Write(e.Body)
	}
	return all.String()
}

func TestAFileGoesFromStepToStepByteForByte(t *testing.T) {
	r := &folderRunner{
		envelope: filesEnvelope(entryOf("chart.png", "image/png"), entryOf("clips/a.mp4", "video/mp4"), entryOf("note.md", "text/markdown")),
		put:      puts(t, map[string]string{"chart.png": picture, "clips/a.mp4": "\x00\xffclip", "note.md": "# Note\n"}),
	}
	h := filesHarness(t, filesManifest, r)
	run := h.start()
	h.drain()
	h.expect(run.ID, Delivered, "look")

	want := map[string]string{"steps/draw/chart.png": picture, "steps/draw/clips/a.mp4": "\x00\xffclip"}
	if len(r.got) != len(want) {
		t.Errorf("look got the files %q, want %q", r.got, want)
	}
	for place, content := range want {
		if r.got[place] != content {
			t.Errorf("look got %q at %s, want %q", r.got[place], place, content)
		}
	}
	revs, err := h.store.Revisions(run.ID + "/chart.png")
	if err != nil || len(revs) != 1 || revs[0].MediaType != "image/png" {
		t.Fatalf("the revisions of the picture are %+v, %v", revs, err)
	}
	stored, err := os.ReadFile(h.kernel.Artifacts.Path(revs[0].Digest))
	if err != nil || string(stored) != picture {
		t.Errorf("the store holds %q, %v, want the bytes of the step", stored, err)
	}

	var b struct {
		Files map[string]map[string]map[string]string `json:"files"`
	}
	if err := json.Unmarshal([]byte(r.bundle), &b); err != nil {
		t.Fatal(err)
	}
	chart := b.Files["draw"]["chart.png"]
	if _, has := chart["content"]; has || chart["path"] != "steps/draw/chart.png" || chart["digest"] != revs[0].Digest || chart["media_type"] != "image/png" {
		t.Errorf("the bundle has the picture as %q", chart)
	}
	if note := b.Files["draw"]["note.md"]; note["content"] != "# Note\n" || note["path"] != "" {
		t.Errorf("the bundle has the text as %q, want its content", note)
	}
	if text := h.journalText(run.ID); strings.Contains(text, "secret-pixels") {
		t.Error("the journal holds the content of the picture")
	}
}

func TestWhatAStepReturnsInItsFolderIsChecked(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(outside, []byte("secret-pixels"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := func(name, to string) func(string) {
		return func(dir string) {
			if err := os.Symlink(to, filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	chart := filesEnvelope(entryOf("chart.png", "image/png"))
	for name, c := range map[string]struct {
		envelope string
		put      func(string)
		want     []string
	}{
		"no such file":          {chart, puts(t, nil), []string{`"draw"`, `"chart.png"`, "no such file"}},
		"a link to the outside": {chart, link("chart.png", outside), []string{`"chart.png"`, "link"}},
		"a folder that is one":  {filesEnvelope(entryOf("clips/secret", "video/mp4")), link("clips", filepath.Dir(outside)), []string{`"clips/secret"`, "no such file"}},
		"a file with no access": {chart, func(dir string) {
			if err := os.WriteFile(filepath.Join(dir, "chart.png"), []byte("secret-pixels"), 0); err != nil {
				t.Fatal(err)
			}
		}, []string{`"chart.png"`, "permission denied"}},
		"a folder":               {chart, puts(t, map[string]string{"chart.png/a": "x"}), []string{`"chart.png"`, "folder"}},
		"a way out":              {filesEnvelope(entryOf("clips/../../secret", "video/mp4")), puts(t, nil), []string{"clips/../../secret", "no place in a folder"}},
		"content in the JSON":    {filesEnvelope(`{"name": "chart.png", "media_type": "image/png", "content": "secret-pixels", "why": "w"}`), puts(t, nil), []string{`"chart.png"`, "leave out content"}},
		"a file it did not name": {filesEnvelope(entryOf("other.png", "image/png")), puts(t, map[string]string{"other.png": picture}), []string{`"other.png"`, "do not declare"}},
		"a text that is none":    {filesEnvelope(entryOf("note.md", "text/markdown")), puts(t, map[string]string{"note.md": picture}), []string{`"note.md"`, "no text"}},
	} {
		t.Run(name, func(t *testing.T) {
			r := &folderRunner{envelope: c.envelope, put: c.put}
			h := filesHarness(t, filesManifest, r)
			run := h.start()
			h.drain()
			h.expect(run.ID, Abandoned, "draw")
			reasons := h.reasons(run.ID)
			if len(reasons) != MaxLaunches {
				t.Fatalf("the failed launches are %q, want %d", reasons, MaxLaunches)
			}
			for _, want := range c.want {
				if !strings.Contains(reasons[0], want) {
					t.Errorf("the reason %q does not name %q", reasons[0], want)
				}
			}
			if strings.Contains(h.journalText(run.ID), "secret-pixels") {
				t.Error("the journal holds content")
			}
		})
	}
}

func TestAFileOverTheLimitEndsTheStepAtOnce(t *testing.T) {
	r := &folderRunner{envelope: filesEnvelope(entryOf("chart.png", "image/png")), put: puts(t, map[string]string{"chart.png": strings.Repeat("x", 2_500_001)})}
	h := filesHarness(t, filesManifest, r)
	h.kernel.Artifacts.MaxFile = 2_500_000
	run := h.start()
	h.drain()
	h.expect(run.ID, Abandoned, "draw")
	text := h.journalText(run.ID)
	for _, want := range []string{"chart.png", "has 2500001 bytes", "at most 2.5 MB"} {
		if !strings.Contains(text, want) {
			t.Errorf("the reason does not name %q", want)
		}
	}
	if r.launches != 1 {
		t.Errorf("the step was launched %d times, want once", r.launches)
	}

	// A file of just the limit passes.
	r = &folderRunner{envelope: r.envelope, put: puts(t, map[string]string{"chart.png": strings.Repeat("x", 2_500_000)})}
	h = filesHarness(t, filesManifest, r)
	h.kernel.Artifacts.MaxFile = 2_500_000
	run = h.start()
	h.drain()
	h.expect(run.ID, Delivered, "look")

	// A file that came in stays: a lower limit later ends no run.
	r = &folderRunner{envelope: r.envelope, put: r.put}
	h = filesHarness(t, filesManifest, r)
	run = h.start()
	if _, err := h.kernel.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	h.kernel.Artifacts.MaxFile = 10
	h.drain()
	h.expect(run.ID, Delivered, "look")
}

func TestAManifestWithFilesIsChecked(t *testing.T) {
	for name, c := range map[string]struct{ old, new, want string }{
		"a way out":                  {`"clips/*"`, `"../*"`, "no place in a folder"},
		"the name of the envelope":   {`{"name": "chart.png", "media_type": "image/png"}, `, `{"name": "envelope.json", "media_type": "image/png"}, `, "envelope"},
		"a file and a folder":        {`"clips/*"`, `"chart.png/*"`, "folder of the other"},
		"the argument of a secret":   {`"module": "./modules/look",`, `"module": "./modules/look", "secrets": {"files": "KEY"},`, "files"},
		"the media type of a memory": {`"application/pdf"`, `"a paper"`, `"paper"`},
	} {
		t.Run(name, func(t *testing.T) {
			src := strings.ReplaceAll(filesManifest, c.old, c.new)
			if src == filesManifest {
				t.Fatal("nothing was changed")
			}
			if _, err := ParseManifest([]byte(src)); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("the error is %v, want one with %q", err, c.want)
			}
		})
	}
}

func TestWhichMediaTypesTravelAsAFile(t *testing.T) {
	for mediaType, want := range map[string]bool{
		"image/png": true, "video/*": true, "audio/mpeg": true, "application/pdf": true, "application/octet-stream": true, "IMAGE/PNG; q=1": true,
		"text/markdown": false, "text/*": false, "*/*": false, "application/json": false, "image/svg+xml": false, "application/yaml": false, "application/ld+json; charset=utf-8": false, "": false,
	} {
		if travelsAsFile(mediaType) != want {
			t.Errorf("travelsAsFile(%q) is %v", mediaType, !want)
		}
	}
	if !(MemoryDecl{MediaType: "*/*"}).TravelsAsFile() || (MemoryDecl{}).TravelsAsFile() {
		t.Error("a memory for */* takes a file of any kind, and one with no media type takes text")
	}
}

func TestARunStartsOnAFile(t *testing.T) {
	r := &folderRunner{envelope: filesEnvelope(), put: puts(t, nil)}
	h := filesHarness(t, filesManifest, r)
	add := func(name, mediaType, content string) {
		t.Helper()
		digest, err := h.store.Artifacts.Put([]byte(content))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.store.AddPersonRevision(Revision{Artifact: name, Digest: digest, MediaType: mediaType, Why: "w"}); err != nil {
			t.Fatal(err)
		}
	}
	add("thesis", "application/pdf", "%PDF\x00\xff")
	add("notes", "text/markdown", "# Notes")

	top := h.runner.top
	if _, err := h.store.BindMemory(top, "paper", "notes", 0); err == nil || !strings.Contains(err.Error(), `"text/markdown"`) || !strings.Contains(err.Error(), `"application/pdf"`) {
		t.Errorf("a text for a memory of PDFs gives %v, want an error with both media types", err)
	}
	h.store.Artifacts.MaxFile = 5
	if _, err := h.store.BindMemory(top, "paper", "thesis", 0); err == nil || !strings.Contains(err.Error(), "thesis@1") || !strings.Contains(err.Error(), "at most 5 bytes") {
		t.Errorf("a file over the limit gives %v, want an error with the file and the limit", err)
	}
	h.store.Artifacts.MaxFile = 0

	bound, err := h.store.BindMemory(top, "paper", "thesis", 0)
	if err != nil {
		t.Fatal(err)
	}
	run := NewRun(NewRunID(), "m", "", top, json.RawMessage(`{"question": "q"}`))
	run.Memory = map[string]BoundMemory{"paper": bound}
	if err := h.store.CreateRun(run); err != nil {
		t.Fatal(err)
	}
	h.drain()
	h.expect(run.ID, Delivered, "look")
	if r.got["memory/paper"] != "%PDF\x00\xff" {
		t.Errorf("look got the files %q, want the paper", r.got)
	}
	var b struct {
		Memory map[string]map[string]any `json:"memory"`
	}
	if err := json.Unmarshal([]byte(r.bundle), &b); err != nil {
		t.Fatal(err)
	}
	if m := b.Memory["paper"]; m["path"] != "memory/paper" || m["media_type"] != "application/pdf" || m["content"] != nil {
		t.Errorf("the bundle has the paper as %v", m)
	}
}

// pictures turns the workflows with a note into ones with a picture.
var pictures = strings.NewReplacer(
	`{"name": "note.md", "media_type": "text/markdown"}`, `{"name": "chart.png", "media_type": "image/png"}`,
	`"name": "note.md"`, `"name": "chart.png"`,
	`{"name": "note.md/*", "media_type": "text/markdown"}`, `{"name": "chart.png/*", "media_type": "image/*"}`,
	`"name": "note.md/*"`, `"name": "chart.png/*"`)

// A file goes through a workflow step, out of one inner run and out of one for
// every item of a list.
func TestAFileComesOutOfAnInnerRun(t *testing.T) {
	for name, c := range map[string]struct {
		list, question string
		want           []string
	}{
		"one run":   {listWorkflow, "a", []string{"steps/score/chart.png"}},
		"of a list": {eachWorkflow, "a\nb", []string{"steps/score/chart.png/1", "steps/score/chart.png/2"}},
	} {
		t.Run(name, func(t *testing.T) {
			wf, err := loadList(t, pictures.Replace(c.list), pictures.Replace(openItem))
			if err != nil {
				t.Fatal(err)
			}
			h := newHarness(t, wf.Topology, nil)
			got := map[string]string{}
			h.kernel.Runner = runnerFunc(func(_ context.Context, _ string, s Step, raw []byte, folders Folders) ([]byte, error) {
				if s.ID == "rate" {
					err := os.WriteFile(filepath.Join(folders.Return, "chart.png"), []byte(picture), 0o644)
					return []byte(filesEnvelope(entryOf("chart.png", "image/png"))), err
				}
				for _, place := range c.want {
					content, err := os.ReadFile(filepath.Join(folders.Files, place))
					if err != nil {
						return nil, err
					}
					got[place] = string(content)
				}
				return []byte(`{"outcome": "done", "output": {"sorted": 1}}`), nil
			})
			run := NewRun(NewRunID(), wf.Dir, "digest", wf.Topology, []byte(`{"question": `+string(jsonText(t, c.question))+`}`))
			if err := h.store.CreateRun(run); err != nil {
				t.Fatal(err)
			}
			h.drain()
			h.expect(run.ID, Delivered, "sort")
			for _, place := range c.want {
				if got[place] != picture {
					t.Errorf("sort got %q at %s, want the picture", got[place], place)
				}
			}
			if strings.Contains(h.journalText(run.ID), "secret-pixels") {
				t.Error("the journal holds the content of the picture")
			}
		})
	}
}

func jsonText(t *testing.T, text string) []byte {
	t.Helper()
	raw, err := json.Marshal(text)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestAWorkflowStepIsCheckedForFiles(t *testing.T) {
	withMemory := func(src, mediaType string) string {
		return strings.TrimSuffix(strings.TrimSpace(src), "}") + `, "memory": {"paper": {"description": "d"` + mediaType + `}}}`
	}
	bound := strings.Replace(listWorkflow, `"inputs": {`, `"memory": {"paper": "paper"}, "inputs": {`, 1)
	writes := `, "write": true`
	pdf, anyFile := `, "media_type": "application/pdf"`, `, "media_type": "*/*"`
	for name, c := range map[string]struct{ list, item, want string }{
		"a file as any text": {strings.ReplaceAll(pictures.Replace(listWorkflow), "image/png", "*/*"), pictures.Replace(openItem), "the same media type"},
		"a file as a question": {strings.NewReplacer(`"entry": "score"`, `"entry": "first"`, `"steps": {`, `"steps": {"first": {"kind": "process", "module": "../modules/rate", "takes": [], "gives": [{"name": "a.png", "media_type": "image/png"}], "on": {"done": "score"}},`,
			`{"input": "question"}`, `{"step": "first", "name": "a.png"}`).Replace(listWorkflow), openItem, "a file and no text"},
		"a PDF for a text":              {withMemory(bound, pdf), withMemory(openItem, ""), "takes text"},
		"a text for a PDF":              {withMemory(bound, ""), withMemory(openItem, pdf), "for text"},
		"any file for a PDF":            {withMemory(bound, anyFile), withMemory(openItem, pdf), "takes application/pdf"},
		"a PDF for any file":            {withMemory(bound, pdf), withMemory(openItem, anyFile), ""},
		"the same for the two":          {withMemory(bound, pdf), withMemory(openItem, pdf), ""},
		"any text for markdown":         {withMemory(bound, `, "media_type": "text/markdown"`), withMemory(openItem, ""), ""},
		"any file written for PDFs":     {withMemory(bound, pdf+writes), withMemory(openItem, anyFile+writes), "writes */*"},
		"any text written for markdown": {withMemory(bound, `, "media_type": "text/markdown"`+writes), withMemory(openItem, writes), "writes text"},
		"a PDF written for PDFs":        {withMemory(bound, pdf+writes), withMemory(openItem, pdf+writes), ""},
		"text for the two, as ever":     {withMemory(bound, ""), withMemory(openItem, ""), ""},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := loadList(t, c.list, c.item)
			if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Errorf("the error is %v, want %q", err, c.want)
			}
		})
	}
}

func TestLaunchHandsOverAndTakesBackAFolder(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "dagger")
	script := `#!/bin/sh
echo "$@" >> ` + dir + `/calls.log
while [ $# -gt 0 ]; do [ "$1" = --path ] && printf '%s' "$ENVELOPE" > "$2/envelope.json"; shift; done
echo "the path of the folder, which is no envelope"
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ENVELOPE", `{"outcome": "limit"}`)
	step := Step{ID: "draw", Kind: KindProcess, Module: dir}
	files, back := t.TempDir(), t.TempDir()
	out, err := (Dagger{Bin: bin}).Launch(context.Background(), dir, step, []byte(`{}`), Folders{Files: files, Return: back})
	if err != nil || string(out) != `{"outcome": "limit"}` {
		t.Errorf("the launch returned %q, %v, want the envelope of the folder", out, err)
	}
	log, _ := os.ReadFile(filepath.Join(dir, "calls.log"))
	if !strings.Contains(string(log), " --files "+files) || !strings.HasSuffix(strings.TrimSpace(string(log)), " export --path "+back) {
		t.Errorf("dagger was called with %s", log)
	}

	// Without an envelope the launch has failed, and an envelope that is a
	// link to a file of this computer is none.
	if err := os.Remove(filepath.Join(back, envelopeFile)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(bin, filepath.Join(back, envelopeFile)); err != nil {
		t.Fatal(err)
	}
	if _, err := readEnvelopeFile(back); err == nil || !strings.Contains(err.Error(), envelopeFile) {
		t.Errorf("an envelope that is a link gives %v", err)
	}
	large := t.TempDir()
	if err := errors.Join(os.WriteFile(filepath.Join(large, envelopeFile), nil, 0o600), os.Truncate(filepath.Join(large, envelopeFile), maxEnvelope+1)); err != nil {
		t.Fatal(err)
	}
	if _, err := readEnvelopeFile(large); err == nil || strings.Contains(err.Error(), "LOOM_MAX_FILE_MB") || !strings.Contains(err.Error(), "67.1 MB") {
		t.Errorf("an envelope that is too large gives %v", err)
	}
	if _, err := readEnvelopeFile(t.TempDir()); err == nil || !strings.Contains(err.Error(), "returns a folder with envelope.json") {
		t.Errorf("a folder without an envelope gives %v", err)
	}
}
