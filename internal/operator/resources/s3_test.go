// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"slices"
	"testing"
)

func TestS3Container(t *testing.T) {
	got := s3Container("s3.us-west-2.amazonaws.com/air-example-data/rayllm-ossci/qwen3-0.6b", "/models/base")
	if got.Image != s3Image {
		t.Errorf("Image:\ngot:  %q\nwant: %q", got.Image, s3Image)
	}
	want := []string{
		"s3", "sync",
		"s3://air-example-data/rayllm-ossci/qwen3-0.6b",
		"/models/base",
		"--no-sign-request",
		"--endpoint-url", "https://s3.us-west-2.amazonaws.com",
		"--region", "us-west-2",
		"--exclude", "*",
		"--include", "*.safetensors",
		"--include", "*.json",
		"--include", "*.txt",
		"--include", "*.model",
		"--include", "*.jinja",
	}
	if !slices.Equal(got.Args, want) {
		t.Errorf("Args:\ngot:  %v\nwant: %v", got.Args, want)
	}
}

func TestS3ContainerCustomEndpoint(t *testing.T) {
	got := s3Container("minio.example.org:9000/models/keys/a%3Fb/", "/models/base")
	for _, want := range []string{
		"s3://models/keys/a?b",
		"https://minio.example.org:9000",
		"us-east-1",
	} {
		if !slices.Contains(got.Args, want) {
			t.Errorf("Args missing %q: %v", want, got.Args)
		}
	}
}

func TestS3Region(t *testing.T) {
	for _, tt := range []struct {
		name     string
		endpoint string
		want     string
	}{
		{"regional", "s3.us-west-2.amazonaws.com", "us-west-2"},
		{"dualstack", "s3.dualstack.eu-west-1.amazonaws.com", "eu-west-1"},
		{"fips", "s3-fips.us-gov-west-1.amazonaws.com", "us-gov-west-1"},
		{"global", "s3.amazonaws.com", "us-east-1"},
		{"custom", "minio.example.org:9000", "us-east-1"},
		{"empty", "", "us-east-1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := s3Region(tt.endpoint); got != tt.want {
				t.Errorf("s3Region(%q):\ngot:  %q\nwant: %q", tt.endpoint, got, tt.want)
			}
		})
	}
}
