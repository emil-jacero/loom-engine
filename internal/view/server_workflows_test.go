package view_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/view"
)

// The tests of the workflow list and the drawing of the viewer server
// (design.md, Interface sheet, Viewer server): GET /api/workflows and
// GET /api/workflows/{name}/drawing through httptest, with Workflows set to
// the repo's workflows folder or to a temp folder. A workflow is named by its
// folder, as loom start names it.

// workflowRow is one row of GET /api/workflows.
type workflowRow struct {
	Name  string `json:"name"`
	Error string `json:"error"`
}

// onWorkflows is the handler of a viewer on loopbackAddr whose Workflows is
// the folder root.
func onWorkflows(t *testing.T, root string) http.Handler {
	t.Helper()
	return view.Server{Store: emptyStore(t), Workflows: root, Addr: loopbackAddr}.Handler()
}

// workflowList gets GET /api/workflows, and fails unless it answers 200 with
// a JSON list.
func workflowList(t *testing.T, h http.Handler) ([]workflowRow, []byte) {
	t.Helper()
	code, raw := fetch(t, h, "/api/workflows")
	if code != http.StatusOK {
		t.Fatalf("GET /api/workflows: %d %s, want 200", code, raw)
	}
	var rows []workflowRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatalf("GET /api/workflows: %s: %v", raw, err)
	}
	return rows, raw
}

// rowNames gives the names of rows, sorted.
func rowNames(rows []workflowRow) []string {
	names := []string{}
	for _, r := range rows {
		names = append(names, r.Name)
	}
	slices.Sort(names)
	return names
}

// oneAgent is a workflow of one agent step that loads.
const oneAgent = `{
  "schema": "loom.workflow/v1",
  "name": "one",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
  }
}`

// unknownEntry is a workflow.json whose entry names a step it does not have.
const unknownEntry = `{
  "schema": "loom.workflow/v1",
  "name": "lost",
  "entry": "nowhere",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
  }
}`

// noModule is a workflow.json whose one step names a module folder that is
// not there.
const noModule = `{
  "schema": "loom.workflow/v1",
  "name": "moduleless",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/missing", "on": {"done": "deliver"}}
  }
}`

// brokenRoot is a workflows folder with the workflow good, which loads, and
// the workflows entry and module, which do not.
func brokenRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	workflowFolder(t, root, "good", oneAgent, "scope")
	workflowFolder(t, root, "entry", unknownEntry, "scope")
	workflowFolder(t, root, "module", noModule)
	return root
}

func TestTheWorkflowListShowsEveryWorkflowOfTheRepo(t *testing.T) {
	// Scenario: Every workflow of the repo is listed
	// Fails when: GET /api/workflows with Workflows set to the repo's workflows folder does not answer 200, leaves out one of cve, deep-research, recall, stub and tender, lists one twice, names a workflow by the name in its manifest and not by its folder (stub's manifest is named deep-research), or gives one of them an error
	rows, raw := workflowList(t, onWorkflows(t, repoWorkflows))
	want := []string{"advisories", "cve", "deep-research", "fix-bug", "recall", "stub", "stub-files", "stub-item", "stub-list", "tender"}
	if got := rowNames(rows); !slices.Equal(got, want) {
		t.Errorf("the workflow list names %v, want %v: %s", got, want, raw)
	}
	for _, r := range rows {
		if r.Error != "" {
			t.Errorf("the workflow %s is listed with the error %q, and it loads", r.Name, r.Error)
		}
	}
}

func TestTheWorkflowListOfAnEmptyFolderIsAnEmptyList(t *testing.T) {
	// Scenario: Every workflow of the repo is listed
	// Fails when: GET /api/workflows with Workflows set to an empty folder answers null, an error or anything but an empty JSON list
	code, raw := fetch(t, onWorkflows(t, t.TempDir()), "/api/workflows")
	if code != http.StatusOK || strings.TrimSpace(string(raw)) != "[]" {
		t.Errorf("GET /api/workflows of an empty folder: %d %s, want 200 []", code, raw)
	}
}

func TestTheWorkflowListLeavesOutWhatIsNoWorkflowFolder(t *testing.T) {
	// Scenario: Every workflow of the repo is listed
	// Fails when: GET /api/workflows lists a folder that holds no workflow.json, or a file that lies in the workflows folder, or leaves out the workflow folder beside them
	root := t.TempDir()
	workflowFolder(t, root, "good", oneAgent, "scope")
	if err := os.MkdirAll(filepath.Join(root, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "notes", "todo.md"), []byte("Nothing here.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("The workflows.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rows, raw := workflowList(t, onWorkflows(t, root))
	if got, want := rowNames(rows), []string{"good"}; !slices.Equal(got, want) {
		t.Errorf("the workflow list names %v, want %v: %s", got, want, raw)
	}
}

func TestABrokenWorkflowIsListedWithItsError(t *testing.T) {
	// Scenario: A broken workflow is listed with its error
	// Fails when: a folder whose workflow.json does not load (an entry step it does not have, or a module folder that is not there) is left out of GET /api/workflows, is listed with no error or with an error that does not name its cause (the step nowhere, the module ./modules/missing), as when only the manifest is parsed, or the folder that loads beside them is listed with an error
	rows, raw := workflowList(t, onWorkflows(t, brokenRoot(t)))
	if got, want := rowNames(rows), []string{"entry", "good", "module"}; !slices.Equal(got, want) {
		t.Fatalf("the workflow list names %v, want %v: %s", got, want, raw)
	}
	cause := map[string]string{"good": "", "entry": "nowhere", "module": "./modules/missing"}
	for _, r := range rows {
		want := cause[r.Name]
		switch {
		case want == "" && r.Error != "":
			t.Errorf("the workflow %s loads, and is listed with the error %q", r.Name, r.Error)
		case want != "" && !strings.Contains(r.Error, want):
			t.Errorf("the workflow %s is listed with the error %q, want an error that names %s", r.Name, r.Error, want)
		}
	}
}

func TestABrokenWorkflowOffersNoDrawing(t *testing.T) {
	// Scenario: A broken workflow is listed with its error
	// Fails when: GET /api/workflows/{name}/drawing of a folder whose workflow.json does not load answers anything but 422, as when it draws the steps that it could parse
	h := onWorkflows(t, brokenRoot(t))
	for _, name := range []string{"entry", "module"} {
		if code, raw := fetch(t, h, "/api/workflows/"+name+"/drawing"); code != http.StatusUnprocessableEntity {
			t.Errorf("GET /api/workflows/%s/drawing: %d %s, want 422", name, code, raw)
		}
	}
}

func TestTheViewerDrawsEveryWorkflowOfTheRepo(t *testing.T) {
	// Scenario: Every workflow of the repo is drawn
	// Fails when: GET /api/workflows/{name}/drawing, for a name of GET /api/workflows on the repo's workflows folder, answers anything but 200, or a drawing other than the golden file of that folder, as when it finds the folder by the name in its manifest (stub's manifest is named deep-research)
	h := onWorkflows(t, repoWorkflows)
	rows, _ := workflowList(t, h)
	if len(rows) == 0 {
		t.Fatal("GET /api/workflows lists no workflow of the repo")
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			code, raw := fetch(t, h, "/api/workflows/"+r.Name+"/drawing")
			if code != http.StatusOK {
				t.Fatalf("GET /api/workflows/%s/drawing: %d %s, want 200", r.Name, code, raw)
			}
			sameAsGolden(t, r.Name, readDrawing(t, raw))
		})
	}
}

func TestTheDrawingOfANameThatIsNoWorkflowIsNotFound(t *testing.T) {
	// Scenario: Every workflow of the repo is drawn
	// Fails when: GET /api/workflows/{name}/drawing answers anything but 404 for a name with no folder, or for a folder that holds no workflow.json
	// Guard: it passes before the route exists, because the page's file server answers 404.
	root := t.TempDir()
	workflowFolder(t, root, "good", oneAgent, "scope")
	if err := os.MkdirAll(filepath.Join(root, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	h := onWorkflows(t, root)
	for _, name := range []string{"unknown", "notes"} {
		if code, raw := fetch(t, h, "/api/workflows/"+name+"/drawing"); code != http.StatusNotFound {
			t.Errorf("GET /api/workflows/%s/drawing: %d %s, want 404", name, code, raw)
		}
	}
}
