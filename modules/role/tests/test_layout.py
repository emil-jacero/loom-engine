"""Run with: python3 -m unittest discover -s modules/role/tests

The Done when line of slice S1 of the change add-recall: the shared package
holds the conversation with the model, the check of a reply and the reader of
the lesson texts, and no other module holds a copy. Since the change
migrate-workflows-to-manifests, the modules of the workflows' steps live under
workflows/<name>/modules/<step>/, so the scan covers those as well as modules/.
"""

import re
import unittest
from pathlib import Path

ROOT = Path(__file__).parents[3]
PACKAGE = ROOT / "modules" / "role"
MOVED_STEP = "workflows/deep-research/modules/research"
READER = re.compile(r"^def (lessons|lessons_section)\(", re.MULTILINE)


def others():
    candidates = [*(ROOT / "modules").iterdir(), *ROOT.glob("workflows/*/modules/*")]
    return sorted(p for p in candidates if p.is_dir() and p != PACKAGE and (p / "src").is_dir())


def scanned():
    return [p.relative_to(ROOT).as_posix() for p in others()]


class NoModuleHoldsACopyOfTheSharedCode(unittest.TestCase):
    # Done when: no module under modules/ or workflows/*/modules/ other than the package
    # holds a file chat.py or role.py.
    def test_no_other_module_holds_chat_py_or_role_py(self):
        self.assertIn(MOVED_STEP, scanned())
        copies = [
            p.relative_to(ROOT).as_posix()
            for module in others()
            for name in ("chat.py", "role.py")
            for p in (module / "src").rglob(name)
        ]
        self.assertEqual(copies, [])

    # Done when (task 1.2): no prompts.py of a module defines the reader of the lesson texts.
    def test_no_prompts_py_of_a_module_defines_the_reader_of_the_lesson_texts(self):
        self.assertIn(MOVED_STEP, scanned())
        readers = [
            p.relative_to(ROOT).as_posix()
            for module in others()
            for p in (module / "src").rglob("prompts.py")
            if READER.search(p.read_text())
        ]
        self.assertEqual(readers, [])


if __name__ == "__main__":
    unittest.main()
