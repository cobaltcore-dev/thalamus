// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"slices"
	"strings"
	"testing"
)

func TestGitContainer(t *testing.T) {
	got := gitContainer("huggingface.co/HuggingFaceTB/SmolLM2-135M-Instruct", "/models/base")
	if got.Image != gitImage {
		t.Errorf("Image:\ngot:  %q\nwant: %q", got.Image, gitImage)
	}
	for _, want := range []string{
		"env",
		"REPO_URL=https://huggingface.co/HuggingFaceTB/SmolLM2-135M-Instruct",
		"OUTPUT_DIR=/models/base",
		"sh",
		"-c",
	} {
		if !slices.Contains(got.Command, want) {
			t.Errorf("Command missing %q: %v", want, got.Command)
		}
	}
	script := strings.Join(got.Command, "\n")
	for _, want := range []string{
		`git_dir="$(mktemp -d /tmp/git.XXXXXX)"`,
		`rm -rf "$git_dir"`,
		`--git-dir="$git_dir"`,
		`--work-tree="$OUTPUT_DIR"`,
		"init --quiet",
		"fetch --depth 1 origin",
		`sparse-checkout set --no-cone "$@"`,
		"reset --hard FETCH_HEAD",
		"clean -fdx",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("Command script missing %q:\n%s", want, script)
		}
	}
	if !slices.Equal(got.Args, modelFilePatterns) {
		t.Errorf("Args:\ngot:  %v\nwant: %v", got.Args, modelFilePatterns)
	}
}

func TestGitContainerCustomHost(t *testing.T) {
	got := gitContainer("gitlab.example.org:8443/group/subgroup/model%20repo/", "/models/base")
	for _, want := range []string{
		"REPO_URL=https://gitlab.example.org:8443/group/subgroup/model%20repo",
		"OUTPUT_DIR=/models/base",
	} {
		if !slices.Contains(got.Command, want) {
			t.Errorf("Command missing %q: %v", want, got.Command)
		}
	}
}
