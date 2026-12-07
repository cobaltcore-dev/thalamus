// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package helpers

import (
	"slices"
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/util/intstr"
)

// basePodSpec mirrors the shape of the default engine pod spec.
func basePodSpec() *corev1.PodSpec {
	return &corev1.PodSpec{
		Containers: []corev1.Container{
			{
				Name: "engine",
				Env: []corev1.EnvVar{
					{Name: "HOME", Value: "/cache"},
					{Name: "HF_HOME", Value: "/cache/huggingface"},
				},
				Ports: []corev1.ContainerPort{
					{Name: "http", ContainerPort: 8000, Protocol: corev1.ProtocolTCP},
				},
				VolumeMounts: []corev1.VolumeMount{
					{Name: "cache", MountPath: "/cache"},
				},
				LivenessProbe: &corev1.Probe{
					HTTPGet:       &corev1.HTTPGetAction{Path: "/health", Port: intstr.FromInt32(8000)},
					PeriodSeconds: 10,
				},
			},
		},
		Volumes: []corev1.Volume{
			{Name: "cache", EmptyDir: &corev1.EmptyDirVolumeSource{}},
			{Name: "dshm", EmptyDir: &corev1.EmptyDirVolumeSource{Medium: corev1.StorageMediumMemory}},
		},
	}
}

func containerByName(t *testing.T, pod *corev1.PodSpec, name string) *corev1.Container {
	t.Helper()
	c := GetContainerByName(pod, name)
	if c == nil {
		t.Fatalf("container %q not found", name)
	}
	return c
}

func volumeByName(t *testing.T, pod *corev1.PodSpec, name string) *corev1.Volume {
	t.Helper()
	for i := range pod.Volumes {
		if pod.Volumes[i].Name == name {
			return &pod.Volumes[i]
		}
	}
	t.Fatalf("volume %q not found", name)
	return nil
}

func TestMergePodSpecs_DeepMergesOverrides(t *testing.T) {
	tests := []struct {
		name  string
		patch *corev1.PodSpec
		check func(t *testing.T, merged corev1.PodSpec)
	}{
		{
			name: "container defaults",
			patch: &corev1.PodSpec{
				Containers: []corev1.Container{
					{Name: "engine", Image: "test/engine:latest"},
				},
			},
			check: func(t *testing.T, merged corev1.PodSpec) {
				c := containerByName(t, &merged, "engine")
				if c.Image != "test/engine:latest" {
					t.Errorf("image:\ngot:  %q\nwant: test/engine:latest", c.Image)
				}
				if !slices.ContainsFunc(c.Env, func(e corev1.EnvVar) bool { return e.Name == "HOME" && e.Value == "/cache" }) {
					t.Errorf("default env dropped: %v", c.Env)
				}
				if len(c.Ports) != 1 || c.Ports[0].ContainerPort != 8000 {
					t.Errorf("default port dropped: %v", c.Ports)
				}
				if len(merged.Volumes) != 2 {
					t.Errorf("default volumes dropped: %v", merged.Volumes)
				}
				if c.LivenessProbe == nil || c.LivenessProbe.HTTPGet == nil {
					t.Errorf("default probe dropped: %+v", c.LivenessProbe)
				}
			},
		},
		{
			name: "volume source fields",
			patch: &corev1.PodSpec{
				Containers: []corev1.Container{{Name: "engine", Image: "test/engine:latest"}},
				Volumes: []corev1.Volume{
					{Name: "dshm", EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: new(resource.MustParse("1Gi"))}},
				},
			},
			check: func(t *testing.T, merged corev1.PodSpec) {
				dshm := volumeByName(t, &merged, "dshm")
				if dshm.EmptyDir == nil {
					t.Fatalf("dshm emptyDir volume not found: %+v", merged.Volumes)
				}
				if dshm.EmptyDir.Medium != corev1.StorageMediumMemory {
					t.Errorf("dshm medium:\ngot:  %q\nwant: Memory", dshm.EmptyDir.Medium)
				}
				if dshm.EmptyDir.SizeLimit == nil || dshm.EmptyDir.SizeLimit.Value() != 1<<30 {
					t.Errorf("dshm sizeLimit:\ngot:  %v\nwant: 1Gi", dshm.EmptyDir.SizeLimit)
				}
			},
		},
		{
			name: "cache emptyDir medium",
			patch: &corev1.PodSpec{
				Containers: []corev1.Container{{Name: "engine", Image: "test/engine:latest"}},
				Volumes: []corev1.Volume{
					{Name: "cache", EmptyDir: &corev1.EmptyDirVolumeSource{Medium: corev1.StorageMediumMemory}},
				},
			},
			check: func(t *testing.T, merged corev1.PodSpec) {
				cache := volumeByName(t, &merged, "cache")
				if cache.EmptyDir == nil {
					t.Fatalf("cache emptyDir volume not found: %+v", merged.Volumes)
				}
				if cache.EmptyDir.Medium != corev1.StorageMediumMemory {
					t.Errorf("cache medium:\ngot:  %q\nwant: Memory", cache.EmptyDir.Medium)
				}
			},
		},
		{
			name: "probe handler fields",
			patch: &corev1.PodSpec{
				Containers: []corev1.Container{
					{
						Name: "engine",
						LivenessProbe: &corev1.Probe{
							HTTPGet: &corev1.HTTPGetAction{Port: intstr.FromInt32(9000)},
						},
					},
				},
			},
			check: func(t *testing.T, merged corev1.PodSpec) {
				probe := containerByName(t, &merged, "engine").LivenessProbe
				if probe == nil || probe.HTTPGet == nil {
					t.Fatalf("liveness httpGet probe not found: %+v", probe)
				}
				if probe.HTTPGet.Path != "/health" {
					t.Errorf("httpGet path:\ngot:  %q\nwant: /health", probe.HTTPGet.Path)
				}
				if probe.HTTPGet.Port.IntValue() != 9000 {
					t.Errorf("httpGet port:\ngot:  %d\nwant: 9000", probe.HTTPGet.Port.IntValue())
				}
				if probe.Exec != nil {
					t.Errorf("probe must have no exec handler: %+v", probe.ProbeHandler)
				}
				if probe.PeriodSeconds != 10 {
					t.Errorf("probe timing dropped:\ngot:  %d\nwant: 10", probe.PeriodSeconds)
				}
			},
		},
		{
			name: "probe timing fields",
			patch: &corev1.PodSpec{
				Containers: []corev1.Container{
					{
						Name:          "engine",
						LivenessProbe: &corev1.Probe{PeriodSeconds: 30},
					},
				},
			},
			check: func(t *testing.T, merged corev1.PodSpec) {
				probe := containerByName(t, &merged, "engine").LivenessProbe
				if probe == nil || probe.HTTPGet == nil {
					t.Fatalf("liveness httpGet probe not found: %+v", probe)
				}
				if probe.HTTPGet.Path != "/health" || probe.HTTPGet.Port.IntValue() != 8000 {
					t.Errorf("httpGet handler:\ngot:  %+v\nwant: /health on 8000", probe.HTTPGet)
				}
				if probe.PeriodSeconds != 30 {
					t.Errorf("probe period:\ngot:  %d\nwant: 30", probe.PeriodSeconds)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged, err := MergePodSpecs(basePodSpec(), tt.patch)
			if err != nil {
				t.Fatalf("MergePodSpecs: %v", err)
			}
			tt.check(t, merged)
		})
	}
}

func TestMergePodSpecs_NilPatchKeepsBase(t *testing.T) {
	base := basePodSpec()
	merged, err := MergePodSpecs(base, nil)
	if err != nil {
		t.Fatalf("MergePodSpecs: %v", err)
	}
	if !slices.EqualFunc(base.Containers, merged.Containers, func(a, b corev1.Container) bool {
		return a.Name == b.Name && a.Image == b.Image
	}) {
		t.Error("nil patch must keep the base containers")
	}
}

func TestMergePodSpecs_EmptyPatchContainersKeepsBaseContainers(t *testing.T) {
	patch := &corev1.PodSpec{
		Volumes: []corev1.Volume{
			{Name: "models", PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: "models-pvc"}},
		},
	}
	merged, err := MergePodSpecs(basePodSpec(), patch)
	if err != nil {
		t.Fatalf("MergePodSpecs: %v", err)
	}
	if GetContainerByName(&merged, "engine") == nil {
		t.Error("empty patch container list must keep the base containers")
	}
	if !slices.ContainsFunc(merged.Volumes, func(v corev1.Volume) bool { return v.Name == "models" }) {
		t.Errorf("patch volume not merged: %v", merged.Volumes)
	}
}

func TestMergePodSpecs_ReplacesVolumeSource(t *testing.T) {
	patch := &corev1.PodSpec{
		Containers: []corev1.Container{{Name: "engine", Image: "test/engine:latest"}},
		Volumes: []corev1.Volume{
			{Name: "cache", PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: "cache-pvc"}},
		},
	}
	merged, err := MergePodSpecs(basePodSpec(), patch)
	if err != nil {
		t.Fatalf("MergePodSpecs: %v", err)
	}

	cache := volumeByName(t, &merged, "cache")
	// A volume with both emptyDir and persistentVolumeClaim is rejected by
	// the API server.
	if cache.EmptyDir != nil {
		t.Errorf("cache volume must have no emptyDir source: %+v", cache.VolumeSource)
	}
	if cache.PersistentVolumeClaim == nil || cache.PersistentVolumeClaim.ClaimName != "cache-pvc" {
		t.Errorf("cache volume source:\ngot:  %+v\nwant: persistentVolumeClaim cache-pvc", cache.VolumeSource)
	}
	if !slices.ContainsFunc(merged.Volumes, func(v corev1.Volume) bool { return v.Name == "dshm" }) {
		t.Errorf("unrelated volume dropped: %v", merged.Volumes)
	}
}

func TestMergePodSpecs_ReplacesEnvValueWithSource(t *testing.T) {
	patch := &corev1.PodSpec{
		Containers: []corev1.Container{
			{
				Name: "engine",
				Env: []corev1.EnvVar{
					{Name: "HF_HOME", ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{Key: "hf-home"},
					}},
				},
			},
		},
	}
	merged, err := MergePodSpecs(basePodSpec(), patch)
	if err != nil {
		t.Fatalf("MergePodSpecs: %v", err)
	}

	c := containerByName(t, &merged, "engine")
	var hfHome *corev1.EnvVar
	for i := range c.Env {
		if c.Env[i].Name == "HF_HOME" {
			hfHome = &c.Env[i]
		}
	}
	if hfHome == nil {
		t.Fatal("HF_HOME env not found")
	}
	// An env var with both value and valueFrom is rejected by the API server.
	if hfHome.Value != "" {
		t.Errorf("HF_HOME must have no value: %+v", hfHome)
	}
	if hfHome.ValueFrom == nil || hfHome.ValueFrom.SecretKeyRef == nil {
		t.Errorf("HF_HOME source:\ngot:  %+v\nwant: secretKeyRef", hfHome.ValueFrom)
	}
	if !slices.ContainsFunc(c.Env, func(e corev1.EnvVar) bool { return e.Name == "HOME" }) {
		t.Errorf("unrelated env dropped: %v", c.Env)
	}
}

func TestMergePodSpecs_ReplacesPortByName(t *testing.T) {
	patch := &corev1.PodSpec{
		Containers: []corev1.Container{
			{
				Name:  "engine",
				Ports: []corev1.ContainerPort{{Name: "http", ContainerPort: 9000, Protocol: corev1.ProtocolTCP}},
			},
		},
	}
	merged, err := MergePodSpecs(basePodSpec(), patch)
	if err != nil {
		t.Fatalf("MergePodSpecs: %v", err)
	}

	// The patch port replaces the default port with the same name.
	c := containerByName(t, &merged, "engine")
	if len(c.Ports) != 1 {
		t.Fatalf("ports:\ngot:  %v\nwant: a single port", c.Ports)
	}
	if c.Ports[0].ContainerPort != 9000 {
		t.Errorf("port:\ngot:  %d\nwant: 9000", c.Ports[0].ContainerPort)
	}
}

func TestMergePodSpecs_UnnamedPatchPortMerges(t *testing.T) {
	// An unnamed patch port merges into the default port by number.
	patch := &corev1.PodSpec{
		Containers: []corev1.Container{
			{
				Name:  "engine",
				Ports: []corev1.ContainerPort{{ContainerPort: 8000, HostPort: 18000, Protocol: corev1.ProtocolTCP}},
			},
		},
	}
	merged, err := MergePodSpecs(basePodSpec(), patch)
	if err != nil {
		t.Fatalf("MergePodSpecs: %v", err)
	}

	c := containerByName(t, &merged, "engine")
	if len(c.Ports) != 1 {
		t.Fatalf("ports:\ngot:  %v\nwant: a single port", c.Ports)
	}
	if c.Ports[0].Name != "http" || c.Ports[0].HostPort != 18000 {
		t.Errorf("port:\ngot:  %+v\nwant: http/8000 with hostPort 18000", c.Ports[0])
	}
}

func TestMergePodSpecs_DuplicatePatchPortNamesKeepLast(t *testing.T) {
	// Sanitization keeps the last duplicate patch port.
	patch := &corev1.PodSpec{
		Containers: []corev1.Container{
			{
				Name: "engine",
				Ports: []corev1.ContainerPort{
					{Name: "metrics", ContainerPort: 9000, Protocol: corev1.ProtocolTCP},
					{Name: "metrics", ContainerPort: 9100, Protocol: corev1.ProtocolTCP},
				},
			},
		},
	}
	merged, err := MergePodSpecs(basePodSpec(), patch)
	if err != nil {
		t.Fatalf("MergePodSpecs: %v", err)
	}

	var count int
	for _, p := range containerByName(t, &merged, "engine").Ports {
		if p.Name == "metrics" {
			count++
			if p.ContainerPort != 9100 {
				t.Errorf("metrics port:\ngot:  %d\nwant: 9100", p.ContainerPort)
			}
		}
	}
	if count != 1 {
		t.Errorf("metrics ports:\ngot:  %d\nwant: exactly one", count)
	}
}

func TestMergePodSpecs_KeepsUnnamedPortWhenNameMoves(t *testing.T) {
	// Moving the default port name to another number must not delete an
	// explicitly configured unnamed port on the old number.
	patch := &corev1.PodSpec{
		Containers: []corev1.Container{
			{
				Name: "engine",
				Ports: []corev1.ContainerPort{
					{Name: "http", ContainerPort: 9000, Protocol: corev1.ProtocolTCP},
					{ContainerPort: 8000, HostPort: 18000, Protocol: corev1.ProtocolTCP},
				},
			},
		},
	}
	merged, err := MergePodSpecs(basePodSpec(), patch)
	if err != nil {
		t.Fatalf("MergePodSpecs: %v", err)
	}

	c := containerByName(t, &merged, "engine")
	var host *corev1.ContainerPort
	for i := range c.Ports {
		if c.Ports[i].ContainerPort == 8000 {
			host = &c.Ports[i]
		}
	}
	if host == nil {
		t.Fatalf("unnamed 8000 port dropped: %v", c.Ports)
	}
	if host.Name != "" {
		t.Errorf("port 8000 name:\ngot:  %q\nwant: empty (inherited http cleared)", host.Name)
	}
	if host.HostPort != 18000 {
		t.Errorf("port 8000 hostPort:\ngot:  %d\nwant: 18000", host.HostPort)
	}
	if !slices.ContainsFunc(c.Ports, func(p corev1.ContainerPort) bool {
		return p.Name == "http" && p.ContainerPort == 9000
	}) {
		t.Errorf("http port 9000 missing: %v", c.Ports)
	}
}

func TestMergePodSpecs_ReplacesProbeHandler(t *testing.T) {
	patch := &corev1.PodSpec{
		Containers: []corev1.Container{
			{
				Name: "engine",
				LivenessProbe: &corev1.Probe{
					Exec: &corev1.ExecAction{Command: []string{"/bin/healthcheck"}},
				},
			},
		},
	}
	merged, err := MergePodSpecs(basePodSpec(), patch)
	if err != nil {
		t.Fatalf("MergePodSpecs: %v", err)
	}

	// The patch handler replaces the default handler and keeps the base
	// timing fields.
	probe := containerByName(t, &merged, "engine").LivenessProbe
	if probe == nil {
		t.Fatal("liveness probe not found")
	}
	if probe.HTTPGet != nil {
		t.Errorf("probe must have no httpGet handler: %+v", probe.ProbeHandler)
	}
	if probe.Exec == nil {
		t.Errorf("probe must keep the exec handler: %+v", probe.ProbeHandler)
	}
	if probe.PeriodSeconds != 10 {
		t.Errorf("probe timing dropped:\ngot:  %d\nwant: 10", probe.PeriodSeconds)
	}
}

func TestMergePodSpecs_AppendsSidecar(t *testing.T) {
	patch := &corev1.PodSpec{
		Containers: []corev1.Container{
			{Name: "engine", Image: "test/engine:latest"},
			{Name: "sidecar", Image: "test/sidecar:latest"},
		},
	}
	merged, err := MergePodSpecs(basePodSpec(), patch)
	if err != nil {
		t.Fatalf("MergePodSpecs: %v", err)
	}
	containerByName(t, &merged, "sidecar")
	containerByName(t, &merged, "engine")
}
