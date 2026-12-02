// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

// Package modelsource parses weight sources into client-facing identities and
// download containers.
package modelsource

import (
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"

	"github.com/cobaltcore-dev/thalamus/api/v1alpha1"
)

const (
	// HuggingFaceDownloadImage is the Hugging Face downloader image.
	HuggingFaceDownloadImage = "ghcr.io/astral-sh/uv:python3.12-dhi"
	// ModelPackImage is the ModelPack downloader image.
	ModelPackImage = "ghcr.io/modelpack/modctl:0.2.3"
	// S3DownloadImage is the S3 downloader image.
	S3DownloadImage = "public.ecr.aws/aws-cli/aws-cli:2.43.2"

	modelVolumeMountPath = "/models"
	// ModelPackStorageDir is modctl's working directory in the model volume.
	ModelPackStorageDir = modelVolumeMountPath + "/.modctl"
	// ModelPackLogDir is modctl's log directory in the model volume.
	ModelPackLogDir = ModelPackStorageDir + "/logs"
)

// modelFilePatterns restricts downloads to weights, configs, and tokenizers.
var modelFilePatterns = []string{"*.safetensors", "*.json", "*.txt", "*.model", "*.jinja"}

// PatternArgs renders the download patterns as repeated flag pairs.
func PatternArgs(flag string) []string {
	args := make([]string, 0, len(modelFilePatterns)*2)
	for _, pattern := range modelFilePatterns {
		args = append(args, flag, pattern)
	}
	return args
}

// Source exposes a parsed weight source's client identity and download container.
type Source interface {
	Identifier() v1alpha1.Identifier
	Container(outputDir string) corev1.Container
}

// Sources holds an artifact's parsed base and optional draft sources.
type Sources struct {
	Base  Source
	Draft Source
}

// ParseArtifact parses an artifact's base and optional draft sources.
func ParseArtifact(artifact *v1alpha1.ModelArtifact) (Sources, error) {
	if artifact == nil {
		return Sources{}, nil
	}

	base, err := Parse(artifact.Spec.Base)
	if err != nil {
		return Sources{}, fmt.Errorf("parse base source: %w", err)
	}
	sources := Sources{Base: base}
	if artifact.Spec.Draft != nil {
		draft, err := Parse(*artifact.Spec.Draft)
		if err != nil {
			return Sources{}, fmt.Errorf("parse draft source: %w", err)
		}
		sources.Draft = draft
	}
	return sources, nil
}

// Identifiers returns the base identifier or one identifier per configured alias.
func (s Sources) Identifiers(aliases []string) []v1alpha1.Identifier {
	var base v1alpha1.Identifier
	if s.Base != nil {
		base = s.Base.Identifier()
	}
	if len(aliases) == 0 {
		if base.Name == "" {
			return nil
		}
		return []v1alpha1.Identifier{base}
	}

	identifiers := make([]v1alpha1.Identifier, len(aliases))
	for i, alias := range aliases {
		identifiers[i] = v1alpha1.Identifier{Name: alias, OwnedBy: base.OwnedBy}
	}
	return identifiers
}

// Parse parses a <scheme>://<source> weight URI.
func Parse(raw string) (Source, error) {
	scheme, rest, ok := strings.Cut(raw, "://")
	if !ok {
		return nil, fmt.Errorf("model source %q has no scheme", raw)
	}

	switch scheme {
	case "hf":
		return newHuggingFaceSource(rest), nil
	case "modelpack":
		return newModelPackSource(rest), nil
	case "s3":
		return newS3Source(rest), nil
	default:
		return nil, fmt.Errorf("unsupported model source scheme %q", scheme)
	}
}

// pathIdentifier uses the first slash-separated segment as the owner.
func pathIdentifier(id string) v1alpha1.Identifier {
	return v1alpha1.Identifier{Name: id, OwnedBy: firstSegment(id)}
}

func firstSegment(s string) string {
	segment, _, _ := strings.Cut(s, "/")
	return segment
}
