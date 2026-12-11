// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// fieldRules extracts a field's XValidation rules from the source so tests cannot drift from the markers.
func fieldRules(t *testing.T, field string) []string {
	t.Helper()
	source, err := os.ReadFile("modelartifact_types.go")
	if err != nil {
		t.Fatalf("read modelartifact_types.go: %v", err)
	}
	lines := strings.Split(string(source), "\n")
	for i, line := range lines {
		if !strings.HasPrefix(line, "\t"+field+" ") {
			continue
		}
		var rules []string
		for j := i - 1; j >= 0 && strings.HasPrefix(lines[j], "\t//"); j-- {
			if rest, ok := strings.CutPrefix(lines[j], "\t// +kubebuilder:validation:XValidation:rule=\""); ok {
				if rule, _, ok := strings.Cut(rest, `"`); ok {
					rules = append(rules, rule)
				}
			}
		}
		if len(rules) == 0 {
			t.Fatalf("no XValidation rules found on field %s", field)
		}
		return rules
	}
	t.Fatalf("field %s not found in modelartifact_types.go", field)
	return nil
}

// matchesURL reports whether url satisfies the matches() operands of the rules.
func matchesURL(rules []string, url string) bool {
	for _, rule := range rules {
		for _, operand := range regexp.MustCompile(`matches\('([^']+)'\)`).FindAllStringSubmatch(rule, -1) {
			if regexp.MustCompile(operand[1]).MatchString(url) {
				return true
			}
		}
	}
	return false
}

// TestSpecWeightsURLValidation pins the spec.base and spec.draft URL validation rules.
func TestSpecWeightsURLValidation(t *testing.T) {
	baseRules := fieldRules(t, "Base")
	draftRules := fieldRules(t, "Draft")
	if !slices.Equal(baseRules, draftRules) {
		t.Errorf("spec.base and spec.draft rules differ:\nbase:  %v\ndraft: %v", baseRules, draftRules)
	}

	for _, tt := range []struct {
		name  string
		url   string
		valid bool
	}{
		{"missing scheme", "arnir0/Tiny-LLM", false},
		{"unknown scheme", "gs://bucket/prefix", false},
		{"hf URL", "hf://HuggingFaceTB/SmolLM2-135M-Instruct", true},
		{"hf missing repo", "hf://HuggingFaceTB", false},
		{"hf nested path", "hf://HuggingFaceTB/SmolLM2/extra", false},
		{"hf query parameter", "hf://HuggingFaceTB/SmolLM2?x=1", false},
		{"hf whitespace", "hf://HuggingFaceTB/Smol LM2", false},
		{"modelpack URL", "modelpack://ghcr.io/modelpack/tiny-qwen:latest", true},
		{"modelpack with port", "modelpack://localhost:5000/models/tiny-qwen", true},
		{"modelpack with digest", "modelpack://ghcr.io/modelpack/tiny-qwen@sha256:" + strings.Repeat("a", 64), true},
		{"modelpack without registry", "modelpack://tiny-qwen:latest", false},
		{"modelpack uppercase path", "modelpack://ghcr.io/Modelpack/Tiny", false},
		{"modelpack empty path segment", "modelpack://ghcr.io//tiny", false},
		{"s3 aws regional endpoint", "s3://s3.us-west-2.amazonaws.com/air-example-data/rayllm-ossci/qwen3-0.6b", true},
		{"s3 custom endpoint with port", "s3://minio.example.org:9000/models/smollm2-135m", true},
		{"s3 percent-encoded key", "s3://s3.amazonaws.com/bucket/keys/a%3Fb", true},
		{"s3 trailing slash", "s3://s3.amazonaws.com/bucket/prefix/", true},
		{"s3 query parameter", "s3://s3.amazonaws.com/bucket/p?region=eu-west-1", false},
		{"s3 fragment", "s3://s3.amazonaws.com/bucket/p#frag", false},
		{"s3 credentials in URI", "s3://key:secret@s3.amazonaws.com/bucket/p", false},
		{"s3 missing prefix", "s3://s3.amazonaws.com/bucket", false},
		{"s3 invalid percent escape", "s3://s3.amazonaws.com/bucket/a%zz", false},
		{"s3 dangling percent", "s3://s3.amazonaws.com/bucket/a%", false},
	} {
		for _, field := range []struct {
			name  string
			rules []string
		}{{"Base", baseRules}, {"Draft", draftRules}} {
			if got := matchesURL(field.rules, tt.url); got != tt.valid {
				t.Errorf("spec.%s: %s: matched %q: got %v, want %v", field.name, tt.name, tt.url, got, tt.valid)
			}
		}
	}
}

func TestModelArtifactHelpers(t *testing.T) {
	artifact := &ModelArtifact{Spec: ModelArtifactSpec{Base: "hf://arnir0/Tiny-LLM"}}
	artifact.Name = "tiny-llm"
	artifact.Generation = 1

	if got := artifact.DownloadJobName(); got != "tiny-llm-download" {
		t.Errorf("DownloadJobName:\ngot:  %q\nwant: tiny-llm-download", got)
	}
	if artifact.UsesPVC() {
		t.Error("artifact without a volume must not use a PVC")
	}
	artifact.Spec.Volume = &ModelArtifactVolume{}
	if artifact.UsesPVC() {
		t.Error("volume without a claim name must not use a PVC")
	}
	artifact.Spec.Volume = &ModelArtifactVolume{ClaimName: "model-data"}
	if !artifact.UsesPVC() {
		t.Error("volume with a claim name must use a PVC")
	}

	if artifact.IsReady() {
		t.Error("artifact without conditions must not be ready")
	}
	artifact.SetReady(metav1.ConditionTrue, ModelArtifactReasonReady, "weights downloaded")
	if !artifact.IsReady() {
		t.Errorf("artifact status:\ngot:  %+v\nwant: ready", artifact.Status)
	}
	artifact.Generation = 2
	if artifact.IsReady() {
		t.Error("readiness observed for an older generation must not count")
	}
}
