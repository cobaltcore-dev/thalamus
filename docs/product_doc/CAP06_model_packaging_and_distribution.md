# CAP-06: Model packaging and distribution

> **Status:** Draft for review. ModelPack packaging, signed OCM distribution with an SBOM, delivery of all model-specific dependencies, and explicit local overrides are confirmed needs. Format and compatibility details remain TBD.

## Purpose and scope

Model maintainers package complete setups for staging-to-production promotion or delivery to independently operated sites, including air-gapped sites. Receiving maintainers can reproduce and manage the setup locally, without public downloads or giving the distributing site control.

This capability applies to scenarios 2 and 4 and staging-to-production promotion. Model training and application prompt/context management are outside scope.

## Responsibilities

- Distributing model maintainer: Prepares versioned, signed releases and their SBOMs under model-owner distribution conditions.
- Receiving model maintainer: Prepares imported setups for deployment, applies explicit local overrides, and manages lifecycle locally.
- Service operator: Sets release, trust, transfer, import, and local-override policies and operates the site's import integration.
- Platform operator: Supplies registries, permitted transfer facilities, credentials, and trust services.
- Provider maintainer: Documents supported model setups, required files, runtime dependencies, and compatibility constraints.

## Product requirements

- ModelPack artifacts must contain model weights, all deployment configuration, and required supporting files. These include model configuration, tokenizers, templates, and any draft models the setup needs. Including a draft model does not establish support for every speculative-decoding configuration.
- An OCM release must contain or reference all required ModelPack artifacts, model-specific runtime images, and dependencies. Delivery must include every dependency even if already present locally; remote-only references are insufficient. Thalamus installation/platform services are CAP-13 prerequisites, not automatically included in each model release.
- OCM wraps ModelPack artifacts for OCI distribution, cryptographic signing, and SBOM delivery. Releases must identify exact contents and declared compatibility requirements. Signatures must bind the identities of model artifacts, runtime dependencies, deployment configuration, and the SBOM. Verification must check the delivered contents as well as the release descriptor.
- External general-purpose OCM integration verifies/imports releases into local OCI storage; Thalamus extracts ModelPack contents and prepares deployment. Thalamus provides no distribution service. Extraction mechanisms remain architecture decisions.
- Import, verification, extraction, and deployment preparation must work with local dependencies and trust information at air-gapped sites. Missing content, failed verification, unsupported formats, or known incompatibilities must block deployment of the affected release and give maintainers enough information to diagnose the problem. CAP-05 governs controlled sourcing and verification. Successful verification alone does not establish serving readiness.
- Signed imports remain unchanged. Receiving maintainers may apply inspectable local overrides for resources, placement, storage bindings, and secret references within site policies; credentials are local. Effective deployments must be traceable to the release and overrides. The original signature does not attest overrides. Import neither activates models automatically nor grants distributor authority.

Updates are new versioned releases. Model replacement and activation follow [CAP-03](CAP03_model_lifecycle_management.md); CAP-04 covers runtime tuning. Rollback and uninterrupted deployment are not promised.

## Remaining decisions and evidence

Open decisions: ModelPack/OCM versions, configuration profile, draft-model relationships, SBOM format/coverage, compatibility/override checks, failure cleanup, and large-release transfer/storage/completion. Signing/trust lifecycle and verification after extraction/preparation require agreement with [CAP-05](CAP05_controlled_artifact_sourcing.md).

The [model-weight distribution](../../website/ipcei-cis-workshop-2026/ocm-model-weights.md) and [OCM installation-packaging](../../website/ipcei-cis-workshop-2026/ocm-packaging.md) experiments provide evidence for parts of this approach. They do not establish that the complete ModelPack/OCM workflow is implemented.

**Sources:** [Product packaging responsibility](thalamus_product.md#what-thalamus-provides), [site-distribution scenario](thalamus_product.md#4-distributing-models-to-independently-operated-sites), [responsibility-boundary analysis](../../maks_explore_prime/obsidian/10%20Architecture/System%20responsibility%20boundary.md), [ModelPack](https://modelpack.org/), and [OCM](https://ocm.software/).
