// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package modelsource

import (
	"slices"
	"testing"

	"github.com/cobaltcore-dev/thalamus/api/v1alpha1"
)

func TestIdentifiers(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		aliases []string
		want    []v1alpha1.Identifier
	}{
		{
			name:   "hugging face uses the repository ID",
			source: "hf://arnir0/Tiny-LLM",
			want:   []v1alpha1.Identifier{{Name: "arnir0/Tiny-LLM", OwnedBy: "arnir0"}},
		},
		{
			name:    "hugging face aliases keep the repository owner",
			source:  "hf://arnir0/Tiny-LLM",
			aliases: []string{"tiny", "tiny-latest"},
			want: []v1alpha1.Identifier{
				{Name: "tiny", OwnedBy: "arnir0"},
				{Name: "tiny-latest", OwnedBy: "arnir0"},
			},
		},
		{
			name:   "modelpack keeps the registry in the name",
			source: "modelpack://ghcr.io/modelpack/tiny-qwen:latest",
			want: []v1alpha1.Identifier{{
				Name: "ghcr.io/modelpack/tiny-qwen:latest", OwnedBy: "modelpack",
			}},
		},
		{
			name:   "s3 uses bucket and prefix without the endpoint",
			source: "s3://s3.us-west-2.amazonaws.com/air-example-data/rayllm-ossci/qwen3-0.6b",
			want: []v1alpha1.Identifier{{
				Name: "air-example-data/rayllm-ossci/qwen3-0.6b", OwnedBy: "air-example-data",
			}},
		},
		{
			name:   "s3 custom endpoint with port",
			source: "s3://minio.example.org:9000/models/smollm2-135m",
			want: []v1alpha1.Identifier{{
				Name: "models/smollm2-135m", OwnedBy: "models",
			}},
		},
		{
			name:   "s3 trailing slash is trimmed",
			source: "s3://s3.amazonaws.com/bucket/prefix/",
			want: []v1alpha1.Identifier{{
				Name: "bucket/prefix", OwnedBy: "bucket",
			}},
		},
		{
			name:    "s3 aliases keep the bucket owner",
			source:  "s3://s3.us-west-2.amazonaws.com/air-example-data/rayllm-ossci/qwen3-0.6b",
			aliases: []string{"qwen3-0.6b"},
			want: []v1alpha1.Identifier{{
				Name: "qwen3-0.6b", OwnedBy: "air-example-data",
			}},
		},
		{
			name:   "identifier without an organization owns itself",
			source: "hf://somemodel",
			want:   []v1alpha1.Identifier{{Name: "somemodel", OwnedBy: "somemodel"}},
		},
		{
			name:   "empty source without aliases yields no identifiers",
			source: "hf://",
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source, err := Parse(tt.source)
			if err != nil {
				t.Fatalf("Parse(): %v", err)
			}
			got := (Sources{Base: source}).Identifiers(tt.aliases)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Identifiers():\ngot:  %v\nwant: %v", got, tt.want)
			}
		})
	}
}

func TestParseArtifact(t *testing.T) {
	draft := "s3://minio.example.org:9000/models/draft-model"
	artifact := &v1alpha1.ModelArtifact{
		Spec: v1alpha1.ModelArtifactSpec{
			Base:  "hf://arnir0/Tiny-LLM",
			Draft: &draft,
		},
	}

	sources, err := ParseArtifact(artifact)
	if err != nil {
		t.Fatalf("ParseArtifact(): %v", err)
	}
	if got := sources.Base.Identifier(); got.Name != "arnir0/Tiny-LLM" || got.OwnedBy != "arnir0" {
		t.Errorf("base identifier: %v", got)
	}
	if got := sources.Draft.Identifier(); got.Name != "models/draft-model" || got.OwnedBy != "models" {
		t.Errorf("draft identifier: %v", got)
	}
}

func TestParseArtifactNil(t *testing.T) {
	sources, err := ParseArtifact(nil)
	if err != nil {
		t.Fatalf("ParseArtifact(nil): %v", err)
	}
	if sources.Base != nil || sources.Draft != nil {
		t.Errorf("ParseArtifact(nil) = %+v, want zero Sources", sources)
	}
}

func TestParseRejectsUnknownSource(t *testing.T) {
	if _, err := Parse("pvc://claim/path"); err == nil {
		t.Fatal("Parse() expected an error for an unsupported scheme")
	}
	if _, err := Parse("arnir0/Tiny-LLM"); err == nil {
		t.Fatal("Parse() expected an error for a missing scheme")
	}
}
