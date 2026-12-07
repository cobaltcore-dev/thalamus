# SPDX-FileCopyrightText: Copyright 2026 SAP SE or an SAP affiliate company and cobaltcore-dev contributors
# SPDX-License-Identifier: Apache-2.0

"""Decide whether a PR needs functional CI from its complete Git diff."""

import os
import subprocess
import sys


def changed_paths(base, head):
    # Three-dot diff excludes unrelated changes on the base branch. Disabling
    # rename detection includes both paths when a file moves into/out of docs.
    result = subprocess.run(
        ["git", "diff", "--name-only", "--no-renames", "-z", f"{base}...{head}", "--"],
        check=True,
        stdout=subprocess.PIPE,
    )
    return [os.fsdecode(path) for path in result.stdout.split(b"\0") if path]


def ci_required(paths):
    # Only skip a nonempty diff entirely inside docs/. Everything else runs CI.
    return not paths or any(not path.startswith("docs/") for path in paths)


if __name__ == "__main__":
    base, head = sys.argv[1:]
    required = ci_required(changed_paths(base, head))
    print(f"run_ci={str(required).lower()}")
