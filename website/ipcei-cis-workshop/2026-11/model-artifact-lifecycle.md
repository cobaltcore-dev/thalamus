---
title: Model Artifact Lifecycle
---

# Model Artifact Lifecycle
One goal of the November 2026 hackathon was to decouple the lifecycle of model
weights from the lifecycle of the instances that serve them. Until then, every
`Model` declared its weights and the engine pulled them from Hugging Face at
each pod start, repeating a multi-gigabyte download for every deployment. A
dedicated `ModelArtifact` resource manages the lifecycle of the model files
once instead:

- Weights can be prefetched onto a PVC and reused across deployments, avoiding
  expensive re-downloads of large models.
- The source is not fixed to Hugging Face. An artifact can point at any OCI
  registry, for example GHCR or Keppel, through its `hf://` or `modelpack://`
  URL.

## The `ModelArtifact` CRD

A `ModelArtifact` is a namespaced resource describing remote model weights:

```yaml
apiVersion: thalamus.cloud/v1alpha1
kind: ModelArtifact
metadata:
  name: smollm2-135m-prefetch
  namespace: thalamus
spec:
  base: hf://HuggingFaceTB/SmolLM2-135M-Instruct   # or modelpack://<registry>/<repo>:<tag>
  volume:
    claimName: model-data                          # optional prefetch target
```
The spec lets operators configure the following attributes:

- `spec.base` is the remote location of the base weights, an `hf://` URL or a
  [`modelpack://`](/ipcei-cis-workshop/2026-11/modelpack-oci-distribution)
  URL. A `Model`'s `artifactRef` points at it, and the engine loads the weights
  from there.
- `spec.draft` is an optional second location for draft weights, used for
  speculative decoding. When set, the draft is downloaded next to the base
  model and passed to the engine via `--spec-model`.
- `spec.volume` is an optional PVC reference. When set, the weights are
  prefetched into the PVC before the model starts. Without it, they are
  downloaded into the engine pod at startup.

A `Model` points at the artifact through `artifactRef` and inherits everything
about the weights, tokenizer, and serving configuration from it. The same
artifact can be referenced by several `Model` resources:

```yaml
apiVersion: thalamus.cloud/v1alpha1
kind: Model
metadata:
  name: smollm2-135m-prefetch
  namespace: thalamus
spec:
  artifactRef:
    name: smollm2-135m-prefetch
  serving:
    engine:
      containers:
        - name: engine
          image: docker.io/vllm/vllm-openai-cpu:v0.27.0
          # ...
```

## Downloading the weights

The artifact can be delivered in two ways, and the operator picks based on
whether `spec.volume` is set.

### 1. Prefetch: a download Job fills a PVC

When the artifact references a PVC, the `ModelArtifact` reconciler applies a
Kubernetes Job named `<artifactName>-download` that pulls the weights into the
volume before the `Model` that references it is ever deployed. The Job runs one
downloader container per fetch (base, and draft when configured), each with
file-pattern filtering so we only pull weights, config, tokenizer, and
prompt-template files:

```go
var modelFilePatterns = []string{"*.safetensors", "*.json", "*.txt", "*.model", "*.jinja"}
```
Downloads run through the Hugging Face CLI for `hf://` sources and through
`modctl` for `modelpack://` sources, see the
[ModelPack post](/ipcei-cis-workshop/2026-11/modelpack-oci-distribution). The
Job uses `RestartPolicy: OnFailure` with a small backoff limit, so transient
network errors retry without human intervention.

### 2. At startup: an init container downloads into the engine pod

When no PVC is set, the weights are downloaded directly into the engine pod
through init containers, which is useful when reusability is not needed or no
PVC storage is available. The downloaders are prepended
so the weights are in place before any user-defined init container runs. The
model path is pinned ahead of the engine's own args so user args cannot drop
it, and a draft is appended last as `--spec-model=<draftPath>` so it overrides
anything the user provided.

This mode needs no storage provisioning and is the closest to the old behavior.
The difference is that the download is now declarative, filtered to the files
that matter, and visible as explicit init containers in the pod spec.

## Demo walkthrough

We ran two models on the demo cluster to compare the source schemes and the
delivery paths: one prefetched its weights into a PVC from Hugging Face, the
other downloaded them directly from a ModelPack artifact in GHCR at startup.

First the prefetch path. The Hugging Face model applies, a download Job fills
a PVC, and the engine only comes up once the weights are in place.

![Hugging Face model prefetched into a PVC by a download Job](/artifact-lifecycle.gif)

The ModelPack model has no PVC, so an init container downloads the weights into
the pod before the engine starts.

![ModelPack model downloaded by an init container at startup](/artifact-no-prefetch.gif)

Deleting an artifact that a model still references is held back by a finalizer
until the model is gone.

![Artifact held by a finalizer while a model still references it](/artifact-protection.gif)

## What's next

There is still work ahead before the artifact lifecycle is production-ready:

- More protocols. `hf://` and `modelpack://` cover today's sources. The
  scheme-agnostic design is meant to grow, so more sources can follow, for
  example weights fetched from an S3 bucket.
- Offload PVC creation. Today the artifact references a PVC you provision
  yourself. In the future the controller can take over that step and create the
  PVC automatically, using a probe to determine the size the model needs.

The CRD is fully documented in the
[Model CRD API reference](/reference/model-crd-api), with ready-to-run examples
in the [`examples/`](https://github.com/cobaltcore-dev/thalamus/tree/main/examples)
directory of the repository.
