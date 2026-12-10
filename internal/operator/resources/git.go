// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"strings"

	corev1 "k8s.io/api/core/v1"
)

const gitImage = "docker.io/alpine/git:2.49.1"

// gitContainer downloads weights with git and sparse checkout.
func gitContainer(location, outputDir string) corev1.Container {
	return corev1.Container{
		Image: gitImage,
		Command: []string{
			"env",
			"REPO_URL=" + gitCloneURL(location),
			"OUTPUT_DIR=" + outputDir,
			"sh", "-c",
			`set -e
git_dir="$(mktemp -d /tmp/git.XXXXXX)"
trap 'rm -rf "$git_dir"' EXIT

mkdir -p "$OUTPUT_DIR"
git --git-dir="$git_dir" --work-tree="$OUTPUT_DIR" init --quiet
git --git-dir="$git_dir" --work-tree="$OUTPUT_DIR" remote add origin "$REPO_URL"
git --git-dir="$git_dir" --work-tree="$OUTPUT_DIR" fetch --depth 1 origin
git --git-dir="$git_dir" --work-tree="$OUTPUT_DIR" sparse-checkout set --no-cone "$@"
git --git-dir="$git_dir" --work-tree="$OUTPUT_DIR" reset --hard FETCH_HEAD
git --git-dir="$git_dir" --work-tree="$OUTPUT_DIR" clean -fdx`,
			"git",
		},
		Args: modelFilePatterns,
	}
}

// gitCloneURL turns a git://<host>/<owner>/<repo> location into an HTTPS clone URL.
func gitCloneURL(location string) string {
	host, repoPath, _ := strings.Cut(location, "/")
	return "https://" + host + "/" + strings.TrimSuffix(repoPath, "/")
}
