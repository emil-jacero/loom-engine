"""Run with: python3 -m unittest discover -s modules/role/tests

The Done when line of slice S1 of the change add-recall: the shared package
holds the conversation with the model, the check of a reply and the reader of
the lesson texts, and no other module under modules/ holds a copy.
"""

import re
import unittest
from pathlib import Path

MODULES = Path(__file__).parents[2]
PACKAGE = "role"
READER = re.compile(r"^def (lessons|lessons_section)\(", re.MULTILINE)


def others():
    return sorted(p for p in MODULES.iterdir() if p.is_dir() and p.name != PACKAGE and (p / "src").is_dir())


class NoModuleHoldsACopyOfTheSharedCode(unittest.TestCase):
    # Done when: no module under modules/ other than the package holds a file chat.py or role.py.
    def test_no_other_module_holds_chat_py_or_role_py(self):
        self.assertIn("research", [p.name for p in others()])
        copies = [
            str(p.relative_to(MODULES))
            for module in others()
            for name in ("chat.py", "role.py")
            for p in (module / "src").rglob(name)
        ]
        self.assertEqual(copies, [])

    # Done when (task 1.2): no prompts.py of a module defines the reader of the lesson texts.
    def test_no_prompts_py_of_a_module_defines_the_reader_of_the_lesson_texts(self):
        readers = [
            str(p.relative_to(MODULES))
            for module in others()
            for p in (module / "src").rglob("prompts.py")
            if READER.search(p.read_text())
        ]
        self.assertEqual(readers, [])


if __name__ == "__main__":
    unittest.main()
