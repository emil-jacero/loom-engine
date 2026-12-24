"""Run with: python3 -m unittest discover -s workflows/deep-research/modules/research/tests

The step module research of the workflow folder workflows/deep-research (spec
deep-research-workflow of the change migrate-workflows-to-manifests): a
standalone Dagger module that exposes run, which the kernel calls with the
bundle and the secret search_key. run keeps the two options search_url and
private_hosts of the function research of modules/research, which the
integration tests use for a search service and pages of their own.

The test reads __init__.py of the Python package of the module, the one
folder under src that holds __init__.py. The file is read, not imported, so
the test runs without Dagger. The launch of run on the local Dagger engine is
tested in internal/kernel/research_integration_test.go.
"""

import ast
import unittest
from pathlib import Path

TESTS = Path(__file__).resolve().parent
STEP = TESTS.parent  # workflows/deep-research/modules/research
ROOT = TESTS.parents[4]


def package_folder(source):
    """Return the folder of the Python package of the step module: the one folder under src that holds this source file, or None."""
    found = sorted((STEP / "src").glob(f"*/{source}"))
    return found[0].parent if len(found) == 1 else None


PACKAGE = package_folder("__init__.py")
MISSING = f"the step module {STEP.relative_to(ROOT)} holds no Python package with __init__.py under src"

# The parameters of run after self, as (name, annotation, has a default).
RUN_PARAMETERS = [
    ("bundle", "File", False),
    ("search_key", "Secret", False),
    ("search_url", "str", True),
    ("private_hosts", "bool", True),
    ("gateway_proxy", "Secret | None", True),
]


def decorator_name(decorator):
    """Return the name of a decorator, with or without its arguments: function for @function and @function(cache="never")."""
    node = decorator.func if isinstance(decorator, ast.Call) else decorator
    return node.attr if isinstance(node, ast.Attribute) else getattr(node, "id", None)


def module_functions():
    """Return the functions of the Dagger object of the step module, by name.

    They are the methods that carry the mark function, in the one class of
    __init__.py that carries the mark object_type.
    """
    tree = ast.parse((PACKAGE / "__init__.py").read_text())
    objects = [n for n in tree.body if isinstance(n, ast.ClassDef) and any(decorator_name(d) == "object_type" for d in n.decorator_list)]
    assert len(objects) == 1, f"__init__.py of the step module research holds {len(objects)} classes marked object_type, not one"
    return {
        n.name: n
        for n in objects[0].body
        if isinstance(n, (ast.FunctionDef, ast.AsyncFunctionDef)) and any(decorator_name(d) == "function" for d in n.decorator_list)
    }


def parameters(function):
    """Return the parameters of a method after self, as (name, annotation, has a default)."""
    args = function.args.args[1:]
    defaults = [None] * (len(args) - len(function.args.defaults)) + list(function.args.defaults)
    return [(a.arg, ast.unparse(a.annotation) if a.annotation else None, d is not None) for a, d in zip(args, defaults)]


class TheStepModuleExposesRun(unittest.TestCase):
    """Requirement: Deep research runs as a manifest folder split across three step modules."""

    def setUp(self):
        self.assertIsNotNone(PACKAGE, MISSING)

    # Each step module SHALL expose run. The module is one step, so run is its
    # one function: no workflow function, and no function of another step.
    def test_the_module_exposes_run_and_no_other_function(self):
        self.assertEqual(sorted(module_functions()), ["run"])

    def test_run_takes_the_bundle_the_secret_search_key_and_the_test_options(self):
        run = module_functions().get("run")
        self.assertIsNotNone(run, "the step module research has no function run")
        self.assertEqual(parameters(run), RUN_PARAMETERS)


if __name__ == "__main__":
    unittest.main()
