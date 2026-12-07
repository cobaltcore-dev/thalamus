// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"slices"

	corev1 "k8s.io/api/core/v1"
)

const (
	modelPackImage      = "ghcr.io/modelpack/modctl:0.2.3"
	modelPackStorageDir = modelVolumeMountPath + "/.modctl"
	modelPackLogDir     = modelPackStorageDir + "/logs"
)

// modelPackContainer downloads weights with the modctl CLI.
func modelPackContainer(repoID, outputDir string) corev1.Container {
	return corev1.Container{
		Image: modelPackImage,
		Args: slices.Concat([]string{
			"fetch",
			"--storage-dir", modelPackStorageDir,
			"--log-dir", modelPackLogDir,
			"--output", outputDir,
			repoID,
		}, patternArgs("--patterns")),
	}
}
