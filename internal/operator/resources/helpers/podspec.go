// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

// Package helpers provides shared helpers for the resource builders.
package helpers

import (
	"encoding/json"
	"reflect"
	"slices"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/strategicpatch"
)

// GetContainerByName returns the container with the given name, or nil.
func GetContainerByName(pod *corev1.PodSpec, name string) *corev1.Container {
	if pod == nil {
		return nil
	}
	for i := range pod.Containers {
		if pod.Containers[i].Name == name {
			return &pod.Containers[i]
		}
	}
	return nil
}

// MergePodSpecs merges patch on top of base using a strategic merge patch:
// keyed lists such as containers merge by name, unset fields keep the base
// value. An empty patch container list keeps the base containers.
func MergePodSpecs(base, patch *corev1.PodSpec) (corev1.PodSpec, error) {
	if patch == nil {
		return *base.DeepCopy(), nil
	}
	p := patch.DeepCopy()
	if len(p.Containers) == 0 {
		p.Containers = base.Containers
	}
	baseJSON, err := json.Marshal(base)
	if err != nil {
		return corev1.PodSpec{}, err
	}
	patchJSON, err := json.Marshal(p)
	if err != nil {
		return corev1.PodSpec{}, err
	}
	merged, err := strategicpatch.StrategicMergePatch(baseJSON, patchJSON, corev1.PodSpec{})
	if err != nil {
		return corev1.PodSpec{}, err
	}
	var out corev1.PodSpec
	if err := json.Unmarshal(merged, &out); err != nil {
		return corev1.PodSpec{}, err
	}
	return sanitizeSpecs(&out, patch), nil
}

// sanitizeSpecs repairs merged entries with mutually exclusive fields.
func sanitizeSpecs(merged, patch *corev1.PodSpec) corev1.PodSpec {
	sanitizeVolumes(merged.Volumes, patch.Volumes)
	sanitizeContainers(merged.Containers, patch.Containers)
	sanitizeContainers(merged.InitContainers, patch.InitContainers)
	return *merged
}

// sanitizeVolumes keeps the patch's source for volumes it overrides by name.
func sanitizeVolumes(merged, patch []corev1.Volume) {
	for i := range merged {
		for _, pv := range patch {
			if merged[i].Name == pv.Name {
				sanitizeExclusive(&merged[i].VolumeSource, &pv.VolumeSource)
			}
		}
	}
}

// sanitizeContainers sanitizes overridden container env, ports, and probes.
func sanitizeContainers(merged, patch []corev1.Container) {
	for i := range merged {
		var pc *corev1.Container
		for j := range patch {
			if patch[j].Name == merged[i].Name {
				pc = &patch[j]
				break
			}
		}
		if pc == nil {
			continue
		}
		sanitizeEnv(merged[i].Env, pc.Env)
		sanitizePorts(&merged[i], pc)
		sanitizeProbes(&merged[i], pc)
	}
}

// sanitizeEnv clears the value or valueFrom the patch did not set.
func sanitizeEnv(merged, patch []corev1.EnvVar) {
	for i := range merged {
		e := &merged[i]
		if e.Value == "" || e.ValueFrom == nil {
			continue
		}
		for _, pe := range patch {
			if pe.Name != e.Name {
				continue
			}
			if pe.ValueFrom != nil {
				e.Value = ""
			} else if pe.Value != "" {
				e.ValueFrom = nil
			}
		}
	}
}

// sanitizePorts removes overridden ports and clears inherited names.
func sanitizePorts(c, pc *corev1.Container) {
	if len(pc.Ports) == 0 {
		return
	}
	numbers := make(map[string]int32, len(pc.Ports))
	unnamed := make(map[int32]bool, len(pc.Ports))
	for _, p := range pc.Ports {
		if p.Name != "" {
			numbers[p.Name] = p.ContainerPort
		} else {
			unnamed[p.ContainerPort] = true
		}
	}
	for i := range c.Ports {
		if !unnamed[c.Ports[i].ContainerPort] {
			continue
		}
		if number, ok := numbers[c.Ports[i].Name]; ok && number != c.Ports[i].ContainerPort {
			c.Ports[i].Name = ""
		}
	}
	c.Ports = slices.DeleteFunc(c.Ports, func(p corev1.ContainerPort) bool {
		number, ok := numbers[p.Name]
		return ok && number != p.ContainerPort
	})
}

// sanitizeProbes replaces probe handlers and keeps the base timing fields.
func sanitizeProbes(c, pc *corev1.Container) {
	sanitizeProbe(c.LivenessProbe, pc.LivenessProbe)
	sanitizeProbe(c.ReadinessProbe, pc.ReadinessProbe)
	sanitizeProbe(c.StartupProbe, pc.StartupProbe)
}

// sanitizeProbe keeps only the probe handlers the patch sets.
func sanitizeProbe(merged, patch *corev1.Probe) {
	if merged == nil || patch == nil {
		return
	}
	sanitizeExclusive(&merged.ProbeHandler, &patch.ProbeHandler)
}

// sanitizeExclusive zeroes the dst fields src does not set.
func sanitizeExclusive[T corev1.VolumeSource | corev1.ProbeHandler](dst, src *T) {
	d, s := reflect.ValueOf(dst).Elem(), reflect.ValueOf(src).Elem()
	set := false
	for i := range d.NumField() {
		if !s.Field(i).IsNil() {
			set = true
			break
		}
	}
	if !set {
		return
	}
	for i := range d.NumField() {
		if s.Field(i).IsNil() {
			d.Field(i).SetZero()
		}
	}
}
