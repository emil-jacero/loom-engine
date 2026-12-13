package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The unit tests of loom start their runs from workflow folders that a
// stand-in for dagger answers from (internal/kernel/testdata/fake-dagger.sh,
// or the test binary of fakepage_test.go). A workflow folder holds
// workflow.json, a loom.workflow/v1 manifest, and one folder for each step
// module under modules/. The manifest names a step module as
// ./modules/<name>. Each agent step calls the function run of its module, so
// the stand-in answers from run.json in the module folder, or from run.N.json
// for the Nth call of that module. It keeps what the last call was handed in
// the same folder: bundle-run.json, and folder-run/ for a snapshot folder. A
// module folder with page.json is a fake page (fakepage_test.go).

// fakeModules maps the name of each module of a workflow folder to its
// files, by file name.
type fakeModules map[string]map[string]string

// writeFakeWorkflow writes the workflow folder dir: workflow.json with the
// manifest, and each module of modules under dir/modules/<name>, with a
// dagger-module.toml and the files given.
func writeFakeWorkflow(t *testing.T, dir, manifest string, modules fakeModules) {
	t.Helper()
	writeTestFile(t, filepath.Join(dir, "workflow.json"), manifest)
	for name, files := range modules {
		writeFakeModule(t, filepath.Join(dir, "modules", name), files)
	}
}

// writeFakeModule writes the module folder dir: a dagger-module.toml and the
// files given, by file name.
func writeFakeModule(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	writeTestFile(t, filepath.Join(dir, "dagger-module.toml"), "name = \""+filepath.Base(dir)+"\"\n")
	for file, content := range files {
		writeTestFile(t, filepath.Join(dir, file), content)
	}
}

// fakeWorkflowsEnv gives the test a new LOOM_HOME, and a new folder of
// workflow folders as LOOM_WORKFLOWS, so that loom start takes the short
// name of each folder in it. The stand-in for dagger is fake-dagger.sh. It
// returns the folder of the workflow folders.
func fakeWorkflowsEnv(t *testing.T) string {
	t.Helper()
	bin, err := filepath.Abs("../../internal/kernel/testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	t.Setenv("LOOM_HOME", t.TempDir())
	t.Setenv("LOOM_WORKFLOWS", root)
	t.Setenv("LOOM_DAGGER", bin)
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")
	return root
}

// pageWorkflowsEnv is fakeWorkflowsEnv with the test binary as the stand-in
// for dagger, so that a module folder with page.json serves a fake page, and
// any other module answers from files through fake-dagger.sh.
func pageWorkflowsEnv(t *testing.T) string {
	t.Helper()
	root := fakeWorkflowsEnv(t)
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs("../../internal/kernel/testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("LOOM_DAGGER", bin)
	t.Setenv(fakeScriptEnv, script)
	return root
}

// moduleOf returns the folder of the module name of the workflow folder
// workflow under root.
func moduleOf(root, workflow, name string) string {
	return filepath.Join(root, workflow, "modules", name)
}
