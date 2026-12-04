---
title: IPCEI-CIS Hackathon @ SAP Innovation Center Potsdam, November 2026
---

# IPCEI-CIS Hackathon @ SAP Innovation Center Potsdam, November 2026

In November 2026, the Thalamus team returned to the SAP Innovation Center in
Potsdam for the second edition of the [IPCEI-CIS](https://ipcei-cis.eu)
hackathon series, this time on the topic of model weights. Until then, weights
in Thalamus were tied to the serving instance: every `Model` declared them, and
the engine fetched them from Hugging Face at startup. We decoupled the lifecycle
of model weights from the lifecycle of the instances that serve them, so this
configuration and download work happens once instead of for every deployment.
On top of that we added OCI-native model distribution through the ModelPack
protocol, allowing weights to be pulled from any OCI registry in addition to
Hugging Face, with Open Component Model signatures to verify their provenance.

## Model Artifact Lifecycle

The new `ModelArtifact` CRD declares where a model's weights come from,
optionally prefetching them into a PVC ahead of time via a download Job. When
no PVC is used, an init container pulls the weights into the engine pod at
startup. The operator tracks download progress in the artifact's `Ready`
condition and prevents deletion while any `Model` still references the artifact.

[Read full post →](/ipcei-cis-workshop/2026-11/model-artifact-lifecycle)

## ModelPack & OCI Model Distribution

[ModelPack](https://modelpack.org) is an open specification for packaging
models as OCI artifacts. With the `modelpack://` source scheme, a
`ModelArtifact` can point at a ModelPack artifact in any OCI registry,
including GHCR, Keppel, or a sovereign registry of our choice, and have
`modctl` fetch the weights instead of a Hugging Face download.

[Read full post →](/ipcei-cis-workshop/2026-11/modelpack-oci-distribution)

## OCM Signature Validation

To prove the provenance of weights delivered through the OCI path, we packaged
the demo models into a single signed OCM component, a "model catalogue" that
references existing ModelPack OCI artifacts. One signature vouches for the whole
set and is verified before any weight is pulled. The component is also a single
unit of transfer, so the entire catalogue can be moved into an air-gapped
environment in one transfer, arriving as a verified component.

[Read full post →](/ipcei-cis-workshop/2026-11/ocm-signature-validation)
