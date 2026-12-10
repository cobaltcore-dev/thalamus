// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"strings"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"

	"github.com/cobaltcore-dev/thalamus/api/v1alpha1"
)

const (
	modelVolumeName        = "model"
	modelVolumeMountPath   = "/models"
	baseModelPath          = modelVolumeMountPath + "/base"
	draftModelPath         = modelVolumeMountPath + "/draft"
	modelDownloadContainer = "model-download"
)

// modelFilePatterns limits downloads to weight, config and tokenizer files.
var modelFilePatterns = []string{"*.safetensors", "*.json", "*.txt", "*.model", "*.jinja"}

// patternArgs renders the patterns as repeated flag pairs, e.g. --include or --patterns.
func patternArgs(flag string) []string {
	args := make([]string, 0, len(modelFilePatterns)*2)
	for _, p := range modelFilePatterns {
		args = append(args, flag, p)
	}
	return args
}

// Protocols supported in spec.base and spec.draft.
const (
	protocolModelPack = "modelpack"
	protocolGit       = "git"
)

// downloadContainers returns one downloader container per weights fetch (base and optional draft).
func downloadContainers(artifact *v1alpha1.ModelArtifact) []corev1.Container {
	containers := []corev1.Container{
		downloadContainer(modelDownloadContainer, artifact.Spec.Base, baseModelPath),
	}
	if artifact.DraftRepoID() != "" {
		containers = append(containers,
			downloadContainer(modelDownloadContainer+"-draft", *artifact.Spec.Draft, draftModelPath))
	}
	return containers
}

// downloadContainer returns the downloader container for one weights fetch.
func downloadContainer(name, source, outputDir string) corev1.Container {
	var container corev1.Container
	switch protocol, repoID, _ := strings.Cut(source, "://"); protocol {
	case protocolModelPack:
		container = modelPackContainer(repoID, outputDir)
	case protocolGit:
		container = gitContainer(repoID, outputDir)
	default:
		container = huggingFaceContainer(repoID, outputDir)
	}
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
func BuildArtifactDownloadJob(artifact *v1alpha1.ModelArtifact, name string) *batchv1.Job {
	claim := artifact.Spec.Volume
	job := &batchv1.Job{
		Spec: batchv1.JobSpec{
			BackoffLimit: new(int32(3)),
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					RestartPolicy:   corev1.RestartPolicyOnFailure,
					SecurityContext: hardenedPodSecurityContext(distrolessNobody, new(distrolessNobody)),
					Containers:      downloadContainers(artifact),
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
	return job
}

// modelDownloadInitContainers returns the init containers downloading weights into the pod-local model volume.
func modelDownloadInitContainers(engine *corev1.Container, artifact *v1alpha1.ModelArtifact) []corev1.Container {
	containers := downloadContainers(artifact)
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
