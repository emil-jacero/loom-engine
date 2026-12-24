"""Run with: python3 -m unittest discover -s workflows/advisories/modules/program/tests

The table of versions and ranges. A wrong no hides an advisory from everybody,
so each ecosystem has the forms that its versions take in real lists.
"""

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "src" / "advisories_program"))
from versions import NO, UNKNOWN, YES, affected  # noqa: E402

TABLE = [
    # npm
    ("npm", "4.17.20", "< 4.17.21", YES),
    ("npm", "4.17.21", "< 4.17.21", NO),
    ("npm", "4.17.9", "< 4.17.21", YES),  # numbers and not letters
    ("npm", "1.6.0", ">= 1.0.0, < 1.6.0", NO),
    ("npm", "0.9.0", ">= 1.0.0, < 1.6.0", NO),
    ("npm", "1.0.0", ">= 1.0.0, < 1.6.0", YES),
    ("npm", "5.0.0-beta.3", "< 5.0.0", YES),  # a beta comes before its release
    ("npm", "5.0.0-beta.11", "<= 5.0.0-beta.9", NO),
    ("npm", "5.0.0-rc.1", "= 5.0.0-beta", NO),
    ("npm", "v1.2.3", "= 1.2.3", YES),
    ("npm", "1.2.3+build.5", "<= 1.2.3", YES),
    ("npm", "1.2", "< 1.2.1", YES),
    ("npm", "3.3.5", "= 3.3.6", NO),
    # pip
    ("pip", "2.31.0", "<= 2.31.0", YES),
    ("pip", "2.31", "<= 2.31.0", YES),
    ("pip", "4.2rc1", "< 4.2", YES),
    ("pip", "4.2.post1", "<= 4.2", NO),
    ("pip", "4.2.dev3", "< 4.2a1", YES),
    ("pip", "1!1.0", "< 2.0", NO),  # an epoch is above every version without one
    ("pip", "2.0.1+cu118", "<= 2.0.1", YES),
    ("pip", "10.0.1", ">= 10.0.0, < 10.0.1", NO),
    # go
    ("go", "v0.17.0", "< 0.17.0", NO),
    ("go", "0.16.0", "< 0.17.0", YES),
    ("go", "v0.0.0-20220314234659-1baeb1ce4c0b", "< 0.0.0-20220315160706-3147a52a75dd", YES),
    ("go", "v0.0.0-20230101000000-abcdefabcdef", ">= 0, < 0.17.0", YES),
    ("go", "v2.0.0+incompatible", "<= 2.0.0", YES),
    # maven
    ("maven", "2.14.1", ">= 2.13.0, < 2.15.0", YES),
    ("maven", "2.17.1", ">= 2.13.0, < 2.15.0", NO),
    ("maven", "4.1.100.Final", "< 4.1.108.Final", YES),
    ("maven", "4.1.108.Final", "< 4.1.108.Final", NO),
    ("maven", "4.1.108", "<= 4.1.108.Final", YES),
    ("maven", "6.0.0-M4", "< 6.0.0", YES),
    ("maven", "6.0.0-RC1", "<= 6.0.0-M9", NO),
    ("maven", "6.0.0-SNAPSHOT", "<= 6.0.0-RC2", NO),
    ("maven", "32.0.0-android", "< 32.0.0-android", NO),
    ("maven", "31.1-jre", "< 32.0.0-android", YES),
    ("maven", "9.4.52.v20230823", "< 9.4.53.v20231009", YES),
    ("maven", "1.0-sp1", "<= 1.0", NO),
    # nuget, rubygems, composer, rust, actions
    ("nuget", "13.0.0-Beta2", "< 13.0.1", YES),
    ("nuget", "8.0.0.1", "<= 8.0.0", NO),
    ("rubygems", "7.0.4.1", ">= 7.0.0, < 7.0.4.2", YES),
    ("rubygems", "7.1.0.rc1", "< 7.1.0", YES),
    ("rubygems", "2.2.6.4", "< 2.2.6.4", NO),
    ("rubygems", "1.0.rc1", "< 1.0.0.pre", NO),  # zeros before the letters do not count
    ("rubygems", "1.16.2-x86_64-linux", "<= 1.16.2", YES),
    ("composer", "v5.4.46", ">= 5.4.0, < 5.4.47", YES),
    ("composer", "2.0.0-RC2", "< 2.0.0", YES),
    ("composer", "2.4.6-p3", "<= 2.4.6-p2", NO),
    ("composer", "2.4.6-p1", "> 2.4.6, <= 2.4.6-p2", YES),
    ("rust", "1.37.0", ">= 1.38.0, < 1.38.2", NO),
    ("actions", "v45.0.7", "<= 45.0.7", YES),
    # not known, and never a no
    ("actions", "v4", "< 4.1.3", UNKNOWN),
    # A bare number is a tag that moves in what we run, and a plain bound in a range.
    ("actions", "43.0.1", "< 41", NO),
    ("actions", "40.1.0", "< 41", YES),
    ("actions", "43.0.1", "<= 45", UNKNOWN),
    # Grafana is released as 10.4.1, and Go counts its commits as 1.9.2-0.<date>.
    ("go", "10.4.1", "< 1.9.2-0.20250514160932-04111e9f2afd", UNKNOWN),
    ("go", "0.21.0", "< 0.0.0-20201216223049-8b5274cf687f", NO),
    ("go", "24.0.0+incompatible", "< 0.0.0-20201216223049-8b5274cf687f", NO),
    ("actions", "0e58ed8671d6b60d0890c21b07f8835ace038e67", "<= 45.0.7", UNKNOWN),
    ("npm", None, "< 1.0.0", UNKNOWN),
    ("npm", "", "< 1.0.0", UNKNOWN),
    ("npm", "latest", "< 1.0.0", UNKNOWN),
    ("npm", "^1.2.0", "< 1.0.0", UNKNOWN),
    ("npm", "1.0.0", "", UNKNOWN),
    ("npm", "1.0.0", None, UNKNOWN),
    ("npm", "1.0.0", "before the summer", UNKNOWN),
    ("npm", "1.0.0", ">= 0.9.0, < next", UNKNOWN),
    ("npm", "0.8.0", ">= 0.9.0, < next", NO),  # one clause alone says no
    ("composer", "dev-main", "< 5.0.0", UNKNOWN),
    ("pub", "1.0.0+1", "< 1.0.0", UNKNOWN),
    ("other", "1.0.0", "< 2.0.0", UNKNOWN),
    ("cobol", "1.0.0", "< 2.0.0", UNKNOWN),
]


class Versions(unittest.TestCase):
    def test_the_table(self):
        for ecosystem, version, vulnerable, want in TABLE:
            with self.subTest(ecosystem=ecosystem, version=version, vulnerable=vulnerable):
                self.assertEqual(affected(ecosystem, version, vulnerable), want)


if __name__ == "__main__":
    unittest.main()
