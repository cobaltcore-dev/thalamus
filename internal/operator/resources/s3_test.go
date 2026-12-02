// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"slices"
	"testing"

	"github.com/cobaltcore-dev/thalamus/api/v1alpha1"
	"github.com/cobaltcore-dev/thalamus/internal/modelsource"
	"github.com/cobaltcore-dev/thalamus/internal/operator/testutil"
)

const s3FixtureBase = "s3://s3.us-west-2.amazonaws.com/air-example-data/rayllm-ossci/qwen3-0.6b"

func TestBuildArtifactDownloadJob_S3(t *testing.T) {
	_, artifact := testutil.Fixture("tiny-llm", "default").Base(s3FixtureBase).Build()
	artifact.Spec.Volume = &v1alpha1.ModelArtifactVolume{ClaimName: "model-data"}

	job, err := BuildArtifactDownloadJob(artifact, artifact.DownloadJobName())
	if err != nil {
		t.Fatalf("BuildArtifactDownloadJob: %v", err)
	}
	c := job.Spec.Template.Spec.Containers[0]

	if c.Image != modelsource.S3DownloadImage {
		t.Errorf("image:\ngot:  %q\nwant: %q", c.Image, modelsource.S3DownloadImage)
	}
	wantArgs := slices.Concat([]string{
		"s3", "sync",
		"s3://air-example-data/rayllm-ossci/qwen3-0.6b",
		baseModelPath,
		"--no-sign-request",
		"--endpoint-url", "https://s3.us-west-2.amazonaws.com",
		"--region", "us-west-2",
		"--exclude", "*",
	}, modelsource.PatternArgs("--include"))
	if !slices.Equal(c.Args, wantArgs) {
		t.Errorf("args:\ngot:  %v\nwant: %v", c.Args, wantArgs)
	}
	checkHardenedContainerSecurityContext(t, c.Name, c.SecurityContext, distrolessNobody)
}

func TestBuildEngineDeployment_S3AndHuggingFace(t *testing.T) {
	model, artifact := testutil.Fixture("tiny-llm", "default").
		Base("s3://minio.example.org:9000/models/base-model").
		Draft("hf://arnir0/Tiny-Draft").Build()

	dep, err := BuildEngineDeployment(model, artifact)
	if err != nil {
		t.Fatalf("BuildEngineDeployment: %v", err)
	}
	init := dep.Spec.Template.Spec.InitContainers
	if len(init) != 2 {
		t.Fatalf("init containers:\ngot:  %d\nwant: 2", len(init))
	}

	// Base and draft resolve their protocols independently.
	base, draft := init[0], init[1]
	if base.Image != modelsource.S3DownloadImage {
		t.Errorf("base container image:\ngot:  %q\nwant: %q", base.Image, modelsource.S3DownloadImage)
	}
	if !slices.Contains(base.Args, "https://minio.example.org:9000") ||
		!slices.Contains(base.Args, "s3://models/base-model") {
		t.Errorf("base container args:\ngot:  %v", base.Args)
	}
	if draft.Image != modelsource.HuggingFaceDownloadImage {
		t.Errorf("draft container image:\ngot:  %q\nwant: %q", draft.Image, modelsource.HuggingFaceDownloadImage)
	}
	if !slices.Contains(draft.Args, "arnir0/Tiny-Draft") {
		t.Errorf("draft container args:\ngot:  %v", draft.Args)
	}
}
