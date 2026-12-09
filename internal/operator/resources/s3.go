// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"net/url"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
)

const (
	s3Image         = "public.ecr.aws/aws-cli/aws-cli:2.43.2"
	s3DefaultRegion = "us-east-1"
)

// s3Container downloads weights with the AWS CLI.
func s3Container(location, outputDir string) corev1.Container {
	endpoint, path, _ := strings.Cut(location, "/")
	bucket, prefix, _ := strings.Cut(path, "/")
	bucket = unescapeOrRaw(bucket)
	prefix = strings.TrimSuffix(unescapeOrRaw(prefix), "/")
	return corev1.Container{
		Image: s3Image,
		Args: slices.Concat([]string{
			"s3", "sync",
			"s3://" + bucket + "/" + prefix,
			outputDir,
			"--no-sign-request",
			"--endpoint-url", "https://" + endpoint,
			"--region", s3Region(endpoint),
			"--exclude", "*",
		}, patternArgs("--include")),
	}
}

// s3Region extracts the AWS region from the endpoint, falling back to us-east-1.
func s3Region(endpoint string) string {
	if label, ok := strings.CutSuffix(endpoint, ".amazonaws.com"); ok && strings.Contains(label, ".") {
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
