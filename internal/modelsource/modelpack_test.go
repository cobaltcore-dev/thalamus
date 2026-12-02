// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package modelsource

import (
	"slices"
	"strings"
	"testing"
)

func TestModelPackContainer(t *testing.T) {
	got := modelPackSource{reference: "ghcr.io/modelpack/tiny-qwen:latest"}.Container("/models/base").Args
	want := []string{
		"fetch",
		"--storage-dir", ModelPackStorageDir,
		"--log-dir", ModelPackLogDir,
		"--output", "/models/base",
		"ghcr.io/modelpack/tiny-qwen:latest",
		"--patterns", "*.safetensors",
		"--patterns", "*.json",
		"--patterns", "*.txt",
		"--patterns", "*.model",
		"--patterns", "*.jinja",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Container() args:\ngot:  %v\nwant: %v", got, want)
	}
	for _, arg := range got {
		if strings.Contains(arg, "modelpack://") {
			t.Errorf("Container() args must strip the modelpack:// scheme: %v", got)
		}
	}
}
