// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package modelsource

import (
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"

	"github.com/cobaltcore-dev/thalamus/api/v1alpha1"
)

// modelPackSource handles modelpack:// sources.
type modelPackSource struct {
	reference string
}

func newModelPackSource(reference string) modelPackSource {
	return modelPackSource{reference: reference}
}

func (s modelPackSource) Identifier() v1alpha1.Identifier {
	// The registry remains part of the artifact identity. Ownership comes from
	// the first repository namespace.
	_, repositoryPath, _ := strings.Cut(s.reference, "/")
	return v1alpha1.Identifier{
		Name:    s.reference,
		OwnedBy: firstSegment(repositoryPath),
	}
}

func (s modelPackSource) Container(outputDir string) corev1.Container {
	return corev1.Container{
		Image: ModelPackImage,
		Args: slices.Concat([]string{
			"fetch",
			"--storage-dir", ModelPackStorageDir,
			"--log-dir", ModelPackLogDir,
			"--output", outputDir,
			s.reference,
		}, PatternArgs("--patterns")),
	}
}
