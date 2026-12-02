// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package modelsource

import (
	"slices"

	corev1 "k8s.io/api/core/v1"

	"github.com/cobaltcore-dev/thalamus/api/v1alpha1"
)

// huggingFaceSource handles hf:// sources.
type huggingFaceSource struct {
	repoID string
}

func newHuggingFaceSource(repoID string) huggingFaceSource {
	return huggingFaceSource{repoID: repoID}
}

func (s huggingFaceSource) Identifier() v1alpha1.Identifier {
	return pathIdentifier(s.repoID)
}

func (s huggingFaceSource) Container(outputDir string) corev1.Container {
	return corev1.Container{
		Image:   HuggingFaceDownloadImage,
		Command: []string{"uvx"},
		Args: slices.Concat(
			// distroless lacks the /bin/sh required by uv's console-script shims.
			// Invoke the module directly.
			[]string{
				"--from", "huggingface_hub",
				"python", "-m", "huggingface_hub.cli.hf",
				"download", s.repoID,
				"--local-dir", outputDir,
			},
			PatternArgs("--include"),
		),
	}
}
