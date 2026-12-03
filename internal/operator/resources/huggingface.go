// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"slices"

	corev1 "k8s.io/api/core/v1"
)

const modelDownloadImage = "ghcr.io/astral-sh/uv:python3.12-dhi"

// huggingFaceContainer downloads weights with the Hugging Face CLI.
func huggingFaceContainer(repoID, outputDir string) corev1.Container {
	return corev1.Container{
		Image:   modelDownloadImage,
		Command: []string{"uvx"},
		Args: slices.Concat(
			// Invoked as a module since uv's console-script shims need /bin/sh, absent from distroless.
			[]string{"--from", "huggingface_hub", "python", "-m", "huggingface_hub.cli.hf", "download", repoID, "--local-dir", outputDir},
			patternArgs("--include"),
		),
		VolumeMounts: []corev1.VolumeMount{modelVolumeMount()},
	}
}
