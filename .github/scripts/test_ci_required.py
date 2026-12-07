# SPDX-FileCopyrightText: Copyright 2026 SAP SE or an SAP affiliate company and cobaltcore-dev contributors
# SPDX-License-Identifier: Apache-2.0

"""Test docs-only CI gating with path classification and temporary Git repositories.

Cover mixed changes, empty and large diffs, additions, deletions, renames,
unusual filenames, unrelated base-branch changes, and invalid revisions.
"""

import os
from pathlib import Path
import subprocess
import tempfile
import unittest

from ci_required import changed_paths, ci_required


class ClassificationTests(unittest.TestCase):
    def test_docs_only(self):
        self.assertFalse(ci_required(["docs/adr/0001.md", "docs/assets/diagram.svg"]))

    def test_mixed_changes(self):
        self.assertTrue(ci_required(["docs/adr/0001.md", "internal/controller/model.go"]))

    def test_non_docs_paths(self):
        for path in ["README.md", "website/index.md", "docs.go", ".github/workflows/checks.yaml"]:
            with self.subTest(path=path):
                self.assertTrue(ci_required([path]))

    def test_empty_diff_runs_ci(self):
        self.assertTrue(ci_required([]))

    def test_large_diff(self):
        paths = [f"docs/{index}.md" for index in range(3500)]
        self.assertFalse(ci_required(paths))
        self.assertTrue(ci_required(paths + ["main.go"]))


class GitDiffTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.previous_directory = os.getcwd()
        os.chdir(self.temp.name)
        self.addCleanup(os.chdir, self.previous_directory)
        self.git("init", "-q")
        self.git("config", "user.name", "CI test")
        self.git("config", "user.email", "ci@example.invalid")
        self.git("config", "commit.gpgsign", "false")
        self.write("docs/adr/decision.md")
        self.write("main.go")
        self.base = self.commit()

    def git(self, *args):
        return subprocess.check_output(["git", *args], stderr=subprocess.PIPE).decode().strip()

    def write(self, name, content="initial\n"):
        path = Path(name)
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content)

    def commit(self):
        self.git("add", "-A")
        self.git("commit", "-qm", "test change")
        return self.git("rev-parse", "HEAD")

    def test_docs_add_modify_delete_and_unusual_names(self):
        self.write("docs/adr/decision.md", "updated\n")
        self.write("docs/assets/space and\nnewline.svg")
        head = self.commit()
        paths = changed_paths(self.base, head)
        self.assertIn("docs/assets/space and\nnewline.svg", paths)
        self.assertFalse(ci_required(paths))
        Path("docs/adr/decision.md").unlink()
        self.assertFalse(ci_required(changed_paths(head, self.commit())))

    def test_code_deletion_runs_ci(self):
        Path("main.go").unlink()
        self.assertTrue(ci_required(changed_paths(self.base, self.commit())))

    def test_rename_into_docs_runs_ci(self):
        self.git("mv", "main.go", "docs/main.go")
        paths = changed_paths(self.base, self.commit())
        self.assertIn("main.go", paths)
        self.assertTrue(ci_required(paths))

    def test_rename_out_of_docs_runs_ci(self):
        self.git("mv", "docs/adr/decision.md", "decision.md")
        paths = changed_paths(self.base, self.commit())
        self.assertIn("decision.md", paths)
        self.assertTrue(ci_required(paths))

    def test_unrelated_base_changes_are_excluded(self):
        self.git("checkout", "-qb", "pr")
        self.write("docs/adr/decision.md", "PR update\n")
        head = self.commit()
        self.git("checkout", "-qb", "base-update", self.base)
        self.write("main.go", "base update\n")
        base = self.commit()
        self.assertEqual(changed_paths(base, head), ["docs/adr/decision.md"])

    def test_invalid_revision_fails(self):
        with self.assertRaises(subprocess.CalledProcessError):
            changed_paths("missing-revision", self.base)


if __name__ == "__main__":
    unittest.main()
