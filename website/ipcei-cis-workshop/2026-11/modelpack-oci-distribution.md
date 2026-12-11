---
title: ModelPack & OCI Model Distribution
---

# ModelPack & OCI Model Distribution

At the November 2026 hackathon we added `modelpack://` as a source scheme of the
`ModelArtifact` CRD, so model weights can be pulled from any OCI registry in
addition to Hugging Face. [ModelPack](https://modelpack.org) is the open
specification behind it, packaging models as OCI artifacts.

## The ModelPack protocol

[ModelPack](https://modelpack.org) is an open specification for wrapping AI
models as OCI artifacts. A model packaged with ModelPack becomes a versioned
artifact in any OCI registry, with a declarative `Modelfile` describing its
layout. The usual OCI mechanics apply, so versioning, authentication, and
mirroring work exactly as they do for container images, and models are pulled
through the registry of our choice.

The artifact's source is no longer fixed to Hugging Face. As long as a model is
packaged with ModelPack, it can live in any registry, such as GHCR or
[Keppel](https://github.com/sapcc/keppel), benefiting from the versioning,
authentication, and mirroring we already use for container images.

## `modelpack://` as an artifact source

In addition to `hf://`, the `ModelArtifact` spec now accepts `modelpack://` as a
source scheme. An artifact referencing a ModelPack artifact looks like this:

```yaml
apiVersion: thalamus.cloud/v1alpha1
kind: ModelArtifact
metadata:
  name: qwen25-0-5b-modelpack
  namespace: thalamus
spec:
  base: modelpack://ghcr.io/modelpack/qwen-qwen2.5-0.5b-instruct:latest
```
Downloading a `modelpack://` artifact uses the same machinery as an `hf://`
one, with a downloader that runs `modctl fetch` in an init container or a
prefetch Job. The same file-pattern filtering applies, so only weights, config,
tokenizer, and prompt files are pulled, not training checkpoints or other
artifacts.

A runnable example lives in
[`examples/model-qwen2.5-0.5b-modelpack.yaml`](https://github.com/thalamus-ai/provider-native/blob/main/examples/model-qwen2.5-0.5b-modelpack.yaml),
serving a small CPU model from `ghcr.io/modelpack/…`.

## What's next

There is still work ahead before model distribution through OCI is
production-ready:

- Authentication for private registries. The demo pulls from public GHCR.
  Production models will live in private registries, which needs first-class
  credential handling in the downloader.
- Caching. Large models are hundreds of gigabytes. The prefetch Job helps, but
  we have not yet optimized repeat pulls across many replicas or clusters.
- An automated pipeline for packaging further models with the ModelPack
  protocol and publishing them to an OCI registry.
