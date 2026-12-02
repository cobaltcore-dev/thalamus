// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"fmt"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"

	"github.com/cobaltcore-dev/thalamus/api/v1alpha1"
	"github.com/cobaltcore-dev/thalamus/internal/modelsource"
)

const (
	modelVolumeName        = "model"
	modelVolumeMountPath   = "/models"
	baseModelPath          = modelVolumeMountPath + "/base"
	draftModelPath         = modelVolumeMountPath + "/draft"
	modelDownloadContainer = "model-download"
)

// downloadContainers returns one downloader container per weights fetch (base and optional draft).
func downloadContainers(sources modelsource.Sources) []corev1.Container {
	containers := []corev1.Container{
		downloadContainer(modelDownloadContainer, sources.Base, baseModelPath),
	}
	if sources.Draft != nil {
		containers = append(containers,
			downloadContainer(modelDownloadContainer+"-draft", sources.Draft, draftModelPath))
	}
	return containers
}

// downloadContainer applies common hardening and volume configuration to a
// parsed source.
func downloadContainer(name string, source modelsource.Source, outputDir string) corev1.Container {
	container := source.Container(outputDir)
	container.Name = name
	container.SecurityContext = hardenedContainerSecurityContext(distrolessNobody)
	container.Env = cacheEnv
	// The weights destination, plus scratch space for the read-only root filesystem.
	container.VolumeMounts = append(container.VolumeMounts,
		modelVolumeMount(),
		corev1.VolumeMount{Name: "cache", MountPath: "/cache"},
		corev1.VolumeMount{Name: "tmp", MountPath: "/tmp"},
	)
	return container
}

// BuildArtifactDownloadJob returns the artifact's prefetch Job.
func BuildArtifactDownloadJob(artifact *v1alpha1.ModelArtifact, name string) (*batchv1.Job, error) {
	sources, err := modelsource.ParseArtifact(artifact)
	if err != nil {
		return nil, fmt.Errorf("parse artifact sources: %w", err)
	}
	containers := downloadContainers(sources)
	claim := artifact.Spec.Volume
	job := &batchv1.Job{
		Spec: batchv1.JobSpec{
			BackoffLimit: new(int32(3)),
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					RestartPolicy:   corev1.RestartPolicyOnFailure,
					SecurityContext: hardenedPodSecurityContext(distrolessNobody, new(distrolessNobody)),
					Containers:      containers,
					Volumes: []corev1.Volume{
						{
							Name: modelVolumeName,
							PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
								ClaimName: claim.ClaimName,
							},
						},
						{Name: "cache", EmptyDir: &corev1.EmptyDirVolumeSource{}},
						{Name: "tmp", EmptyDir: &corev1.EmptyDirVolumeSource{}},
					},
				},
			},
		},
	}
	job.Name = name
	job.Namespace = artifact.Namespace
	return job, nil
}

// modelDownloadInitContainers returns the init containers downloading weights into the pod-local model volume.
func modelDownloadInitContainers(engine *corev1.Container, sources modelsource.Sources) []corev1.Container {
	containers := downloadContainers(sources)
	for i := range containers {
		containers[i].Env = engine.Env
		for _, m := range engine.VolumeMounts {
			containers[i].VolumeMounts = setVolumeMount(containers[i].VolumeMounts, m)
		}
	}
	return containers
}

// ModelVolume returns the artifact's model volume.
func ModelVolume(artifact *v1alpha1.ModelArtifact) corev1.Volume {
	return corev1.Volume{
		Name: modelVolumeName,
		PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
			ClaimName: artifact.Spec.Volume.ClaimName,
		},
	}
}

// modelEmptyDirVolume returns the pod-local model volume.
func modelEmptyDirVolume() corev1.Volume {
	return corev1.Volume{
		Name:     modelVolumeName,
		EmptyDir: &corev1.EmptyDirVolumeSource{},
	}
}

func modelVolumeMount() corev1.VolumeMount {
	return corev1.VolumeMount{Name: modelVolumeName, MountPath: modelVolumeMountPath}
}

func setVolume(volumes []corev1.Volume, volume corev1.Volume) []corev1.Volume {
	for i := range volumes {
		if volumes[i].Name == volume.Name {
			volumes[i] = volume
			return volumes
		}
	}
	return append(volumes, volume)
}

func setVolumeMount(mounts []corev1.VolumeMount, mount corev1.VolumeMount) []corev1.VolumeMount {
	for i := range mounts {
		if mounts[i].Name == mount.Name {
			mounts[i] = mount
			return mounts
		}
	}
	return append(mounts, mount)
}
