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

// CalledCommand is the hidden command of loom that builds the modules which
// other modules call. It runs in a container, as BuildCalled.
const CalledCommand = "engine-build-called"

// callerName is the name of the module that calls those that are to be built.
const callerName = "loom-build"

// The caller only starts loom, with the API of Dagger. The argument now is
// another one each time, so Dagger takes no answer from before.
const (
	callerConfig = "name = \"" + callerName + "\"\n\n[runtime]\n  source = \"dang\"\n"
	callerSource = `type LoomBuild {
  pub called(loom: File!, modules: String!, now: String!): String! {
    container
      .withFile("/loom", loom)
      .withEnvVariable("NOW", now)
      .withExec(["/loom", "` + CalledCommand + `", modules], experimentalPrivilegedNesting: true)
      .stdout
  }
}
`
)

// calledModule is a module and the address by which a client names it.
type calledModule struct {
	Address string
	Module  loadedModule
}

// constructCalled calls the constructors of modules that the module of a step
// calls, as that module does.
//
// Dagger knows a module that is called from a module by its path in the tree
// of the caller, and one that is loaded from outside by none. What it built
// for the one it does not use for the other. So a module that the build loads
// from outside is built again in the launch, where no container gets a
// package. That goes unseen for as long as the installer takes the index of
// the packages from its cache, which is ten minutes.
//
// Only a module can load a module in this way. So this puts one beside the
// files of the called ones, in a tree of its own with the same paths. Which
// module calls makes no difference to Dagger.
func (d Dagger) constructCalled(ctx context.Context, s daggerSession, dir, step string, called []string) error {
	root, err := s.contextOf(ctx, step)
	if err != nil {
		return err
	}
	tree, err := os.MkdirTemp(dir, "called-*")
	if err != nil {
		return err
	}
	var modules []calledModule
	copied := map[string]bool{}
	for _, module := range called {
		at, err := within(root, module)
		if err != nil {
			return err
		}
		if err := s.copyCalled(ctx, root, at, tree, copied); err != nil {
			return fmt.Errorf("%s: %w", module, err)
		}
		loaded, err := s.load(ctx, module)
		if err != nil {
			return fmt.Errorf("%s: %w", module, err)
		}
		modules = append(modules, calledModule{path.Join("/", at), loaded})
	}
	caller, err := os.MkdirTemp(tree, callerName+"-*")
	if err != nil {
		return err
	}
	for name, text := range map[string]string{"dagger-module.toml": callerConfig, "main.dang": callerSource} {
		if err := os.WriteFile(filepath.Join(caller, name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	// Dagger takes the folder with the repository as the top of the tree.
	if err := os.MkdirAll(filepath.Join(tree, ".git"), 0o755); err != nil {
		return err
	}
	loom, err := d.Closed.Engine.LoomProgram()
	if err != nil {
		return err
	}
	descriptions, err := json.Marshal(modules)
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
	if err := s.query(ctx, `query($loom: ID!, $modules: String!, $now: String!) { loomBuild { called(loom: $loom, modules: $modules, now: $now) } }`,
		map[string]any{"loom": given.Host.File.ID, "modules": string(descriptions), "now": NewRunID()}, &answer); err != nil {
		return err
	}
	if answer.LoomBuild.Called != "" {
		return errors.New(answer.LoomBuild.Called)
	}
	return nil
}

// contextOf returns the top of the tree of a module, from which a client in it
// names other modules.
func (s daggerSession) contextOf(ctx context.Context, module string) (string, error) {
	var source struct {
		ModuleSource struct{ LocalContextDirectoryPath string }
	}
	err := s.query(ctx, `query($module: String!) { moduleSource(refString: $module) { localContextDirectoryPath } }`,
		map[string]any{"module": module}, &source)
	return source.ModuleSource.LocalContextDirectoryPath, err
}

// within returns the path of a module from the top of the tree.
func within(root, module string) (string, error) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(module)
	if err != nil {
		return "", err
	}
	at, err := filepath.Rel(root, real)
	if err != nil || !filepath.IsLocal(at) {
		return "", fmt.Errorf("the module %s is not in the tree %s of the module that calls it", module, root)
	}
	return at, nil
}

// copyCalled copies to a folder the files that Dagger takes from the tree for
// a module that is called, and for those that it depends on. Among them are
// files that a .gitignore names, such as __pycache__, which Dagger leaves out
// of a module that it loads from outside.
func (s daggerSession) copyCalled(ctx context.Context, root, at, to string, copied map[string]bool) error {
	if copied[at] {
		return nil
	}
	copied[at] = true
	var source struct {
		Host struct {
			Directory struct {
				AsModuleSource struct {
					Dependencies []struct{ Kind, SourceRootSubpath string }
				}
			}
		}
	}
	if err := s.query(ctx, `query($root: String!, $at: String!, $to: String!) { host { directory(path: $root, exclude: [".git"]) {
		asModuleSource(sourceRootPath: $at) { contextDirectory { export(path: $to) } dependencies { kind sourceRootSubpath } } } } }`,
		map[string]any{"root": root, "at": at, "to": to}, &source); err != nil {
		return err
	}
	for _, dependency := range source.Host.Directory.AsModuleSource.Dependencies {
		if dependency.Kind != "DIR_SOURCE" {
			continue // it is not in the tree
		}
		if err := s.copyCalled(ctx, root, dependency.SourceRootSubpath, to, copied); err != nil {
			return err
		}
	}
	return nil
}

// BuildCalled runs in the container that constructCalled starts. It has the
// session serve each module at its address, as the client of a module does,
// and calls its constructor. The error goes to standard output, because Dagger
// says of a command that failed only its exit code.
func BuildCalled(ctx context.Context, modules string) error {
	if err := buildCalled(ctx, modules); err != nil {
		fmt.Print(err)
	}
	return nil
}

func buildCalled(ctx context.Context, descriptions string) error {
	var modules []calledModule
	if err := json.Unmarshal([]byte(descriptions), &modules); err != nil {
		return err
	}
	port, err := strconv.Atoi(os.Getenv("DAGGER_SESSION_PORT"))
	if err != nil {
		return fmt.Errorf("the container got no session of Dagger: %w", err)
	}
	s := daggerSession{Port: port, Token: os.Getenv("DAGGER_SESSION_TOKEN")}
	for _, called := range modules {
		if err := s.query(ctx, `query($address: String!) { serveModule(address: $address) }`, map[string]any{"address": called.Address}, nil); err != nil {
			return fmt.Errorf("%s: %w", called.Address, err)
		}
		if err := s.callConstructor(ctx, called.Module); err != nil {
			return fmt.Errorf("%s: %w", called.Address, err)
		}
	}
	return nil
}
