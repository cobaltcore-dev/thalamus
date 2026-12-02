// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package modelsource

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// celS3Pattern extracts the S3 grammar from the spec.base CEL rule.
func celS3Pattern(t *testing.T) string {
	t.Helper()
	source, err := os.ReadFile("../../api/v1alpha1/modelartifact_types.go")
	if err != nil {
		t.Fatalf("read modelartifact_types.go: %v", err)
	}
	for _, match := range regexp.MustCompile(`rule="([^"]+)"`).FindAllSubmatch(source, -1) {
		for _, operand := range regexp.MustCompile(`matches\('([^']+)'\)`).FindAllStringSubmatch(string(match[1]), -1) {
			if pattern := operand[1]; strings.HasPrefix(pattern, "^s3") {
				return pattern
			}
		}
	}
	t.Fatal("no s3 grammar found in the spec.base XValidation rule")
	return ""
}

func TestParseS3URI(t *testing.T) {
	// Ensure the parser and CEL admission accept the same locations.
	cel := regexp.MustCompile(celS3Pattern(t))
	for _, tt := range []struct {
		name, uri, endpoint, bucket, prefix string
	}{
		{
			name:     "aws regional endpoint",
			uri:      "s3://s3.us-west-2.amazonaws.com/air-example-data/rayllm-ossci/qwen3-0.6b",
			endpoint: "s3.us-west-2.amazonaws.com", bucket: "air-example-data",
			prefix: "rayllm-ossci/qwen3-0.6b",
		},
		{
			name:     "custom endpoint with port",
			uri:      "s3://minio.example.org:9000/models/smollm2-135m",
			endpoint: "minio.example.org:9000", bucket: "models", prefix: "smollm2-135m",
		},
		{
			name:     "trailing slash is trimmed",
			uri:      "s3://s3.amazonaws.com/b/p/",
			endpoint: "s3.amazonaws.com", bucket: "b", prefix: "p",
		},
		{
			name:     "percent-encoded prefix is decoded for download",
			uri:      "s3://s3.amazonaws.com/b/keys/a%3Fb",
			endpoint: "s3.amazonaws.com", bucket: "b", prefix: "keys/a?b",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source, err := Parse(tt.uri)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.uri, err)
			}
			s3, ok := source.(s3Source)
			if !ok {
				t.Fatalf("Parse(%q) returned %T, want s3Source", tt.uri, source)
			}
			if s3.endpoint != tt.endpoint {
				t.Errorf("endpoint:\ngot:  %q\nwant: %q", s3.endpoint, tt.endpoint)
			}
			wantLocation := "s3://" + tt.bucket + "/" + tt.prefix
			if !slices.Contains(s3.Container("/models/base").Args, wantLocation) {
				t.Errorf("Container() args missing %q: %v", wantLocation, s3.Container("/models/base").Args)
			}
			if !cel.MatchString(tt.uri) {
				t.Errorf("parser accepts %q but the CEL rule rejects it", tt.uri)
			}
		})
	}
}

func TestS3LocationRegion(t *testing.T) {
	for _, tt := range []struct{ name, endpoint, want string }{
		{"regional", "s3.us-west-2.amazonaws.com", "us-west-2"},
		{"dualstack", "s3.dualstack.eu-west-1.amazonaws.com", "eu-west-1"},
		{"fips", "s3-fips.us-gov-west-1.amazonaws.com", "us-gov-west-1"},
		{"global", "s3.amazonaws.com", "us-east-1"},
		{"custom endpoint", "minio.example.org:9000", "us-east-1"},
		{"empty endpoint", "", "us-east-1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := (s3Source{endpoint: tt.endpoint}).Region(); got != tt.want {
				t.Errorf("Region() of %q:\ngot:  %q\nwant: %q", tt.endpoint, got, tt.want)
			}
		})
	}
}
