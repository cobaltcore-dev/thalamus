// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package modelsource

import (
	"net/url"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"

	"github.com/cobaltcore-dev/thalamus/api/v1alpha1"
)

const s3DefaultRegion = "us-east-1"

// s3Source handles s3:// sources.
type s3Source struct {
	endpoint string
	bucket   string
	prefix   string
}

func newS3Source(location string) s3Source {
	endpoint, path, _ := strings.Cut(location, "/")
	bucket, prefix, _ := strings.Cut(path, "/")
	return s3Source{
		endpoint: endpoint,
		bucket:   bucket,
		prefix:   strings.TrimSuffix(prefix, "/"),
	}
}

func (s s3Source) Identifier() v1alpha1.Identifier {
	// The endpoint is transport configuration. Use the canonical bucket/prefix
	// as the client-facing identity.
	name := s.bucket
	if s.prefix != "" {
		name += "/" + s.prefix
	}
	return v1alpha1.Identifier{Name: name, OwnedBy: s.bucket}
}

func (s s3Source) Container(outputDir string) corev1.Container {
	// Decode percent-encoded key characters for the CLI.
	bucket := unescapeOrRaw(s.bucket)
	prefix := strings.TrimSuffix(unescapeOrRaw(s.prefix), "/")
	return corev1.Container{
		Image: S3DownloadImage,
		Args: slices.Concat(
			[]string{
				"s3", "sync",
				"s3://" + bucket + "/" + prefix,
				outputDir,
				"--no-sign-request",
				"--endpoint-url", "https://" + s.endpoint,
				"--region", s.Region(),
				"--exclude", "*", // sync includes everything by default
			},
			PatternArgs("--include"),
		),
	}
}

// Region extracts the AWS region from the endpoint. It falls back to us-east-1.
func (s s3Source) Region() string {
	if label, ok := strings.CutSuffix(s.endpoint, ".amazonaws.com"); ok && strings.Contains(label, ".") {
		return label[strings.LastIndex(label, ".")+1:]
	}
	return s3DefaultRegion
}

func unescapeOrRaw(s string) string {
	if decoded, err := url.PathUnescape(s); err == nil {
		return decoded
	}
	return s
}
