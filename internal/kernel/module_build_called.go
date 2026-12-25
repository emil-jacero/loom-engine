package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
)

// CalledCommand is the hidden command of loom that builds a module which
// another module calls. It runs in a container, as BuildCalled.
const CalledCommand = "engine-build-called"

// callerName is the folder and the name of the module that calls the one that
// is to be built.
const callerName = "loom-build"

// The caller only starts loom, with the API of Dagger. The argument now is
// another one each time, so Dagger takes no answer from before.
const (
	callerConfig = "name = \"" + callerName + "\"\n\n[runtime]\n  source = \"dang\"\n"
	callerSource = `type LoomBuild {
  pub called(loom: File!, address: String!, module: String!, now: String!): String! {
    container
      .withFile("/loom", loom)
      .withEnvVariable("NOW", now)
      .withExec(["/loom", "` + CalledCommand + `", address, module], experimentalPrivilegedNesting: true)
      .stdout
  }
}
`
)

// constructCalled calls the constructor of a module as another module does.
//
// Dagger knows a module that is called from a module by its path in the tree
// of the caller, and one that is loaded from outside by none. What it built
// for the one it does not use for the other. So a module that the build loads
// from outside is built again in the launch, where no container gets a
// package. That goes unseen for as long as the installer takes the index of
// the packages from its cache, which is ten minutes.
//
// Only a module can load a module in this way. So this puts one beside the
// files of the module, in a tree of its own with the same paths. Which module
// calls makes no difference to Dagger.
func (d Dagger) constructCalled(ctx context.Context, s daggerSession, dir, module string) error {
	called, err := s.load(ctx, module)
	if err != nil {
		return err
	}
	tree, err := os.MkdirTemp(dir, "called-*")
	if err != nil {
		return err
	}
	var source struct {
		ModuleSource struct{ SourceRootSubpath, LocalContextDirectoryPath string }
	}
	if err := s.query(ctx, `query($module: String!) { moduleSource(refString: $module) { sourceRootSubpath localContextDirectoryPath } }`,
		map[string]any{"module": module}, &source); err != nil {
		return err
	}
	// The folder gets the files that Dagger takes from the tree for a module
	// that is called. Among them are those that a .gitignore names, such as
	// __pycache__, which it leaves out of a module that it loads from outside.
	if err := s.query(ctx, `query($root: String!, $at: String!, $tree: String!) { host { directory(path: $root, exclude: [".git"]) {
		asModuleSource(sourceRootPath: $at) { contextDirectory { export(path: $tree) } } } } }`,
		map[string]any{"root": source.ModuleSource.LocalContextDirectoryPath, "at": source.ModuleSource.SourceRootSubpath, "tree": tree}, nil); err != nil {
		return err
	}
	caller := filepath.Join(tree, callerName)
	if err := os.Mkdir(caller, 0o755); err != nil {
		return err
	}
	for name, text := range map[string]string{"dagger-module.toml": callerConfig, "main.dang": callerSource} {
		if err := os.WriteFile(filepath.Join(caller, name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	// Dagger takes the folder with the repository as the top of the tree.
	if err := os.Mkdir(filepath.Join(tree, ".git"), 0o755); err != nil {
		return err
	}
	loom, err := d.Closed.Engine.LoomProgram()
	if err != nil {
		return err
	}
	description, err := json.Marshal(called)
	if err != nil {
		return err
	}
	var given struct {
		Host struct{ File struct{ ID string } }
	}
	if err := s.query(ctx, `query($caller: String!, $loom: String!) { moduleSource(refString: $caller) { asModule { serve } } host { file(path: $loom) { id } } }`,
		map[string]any{"caller": caller, "loom": loom}, &given); err != nil {
		return err
	}
	var answer struct {
		LoomBuild struct{ Called string }
	}
	if err := s.query(ctx, `query($loom: ID!, $address: String!, $module: String!, $now: String!) { loomBuild { called(loom: $loom, address: $address, module: $module, now: $now) } }`,
		map[string]any{"loom": given.Host.File.ID, "address": path.Join("/", source.ModuleSource.SourceRootSubpath), "module": string(description), "now": NewRunID()}, &answer); err != nil {
		return err
	}
	if answer.LoomBuild.Called != "" {
		return errors.New(answer.LoomBuild.Called)
	}
	return nil
}

// BuildCalled runs in the container that constructCalled starts. It has the
// session serve the module at the address, as the client of a module does, and
// calls its constructor. The error goes to standard output, because Dagger
// says of a command that failed only its exit code.
func BuildCalled(ctx context.Context, address, description string) error {
	if err := buildCalled(ctx, address, description); err != nil {
		fmt.Print(err)
	}
	return nil
}

func buildCalled(ctx context.Context, address, description string) error {
	var module loadedModule
	if err := json.Unmarshal([]byte(description), &module); err != nil {
		return err
	}
	port, err := strconv.Atoi(os.Getenv("DAGGER_SESSION_PORT"))
	if err != nil {
		return fmt.Errorf("the container got no session of Dagger: %w", err)
	}
	s := daggerSession{Port: port, Token: os.Getenv("DAGGER_SESSION_TOKEN")}
	if err := s.query(ctx, `query($address: String!) { serveModule(address: $address) }`, map[string]any{"address": address}, nil); err != nil {
		return err
	}
	return s.callConstructor(ctx, module)
}
