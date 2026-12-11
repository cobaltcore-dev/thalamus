# CAP-05: Controlled artifact sourcing

> **Status:** Draft for review. Controlled OCI sourcing and mandatory integrity and signature verification are confirmed needs. CAP-06 specifies ModelPack packaging within signed OCM releases.

## Purpose and scope

Model maintainers deploy models using weights, runtime images, and required files from OCI registries the organization controls. They can identify exactly which artifacts each deployment uses. A public model registry or internet download service is not required.

This capability applies to scenarios 1, 2, and 4. In scenario 3, artifact sourcing remains the remote site's responsibility.

## Responsibilities

- Model maintainer: Selects artifact references and configures deployment access within service policies and model-owner conditions.
- Service operator: Defines permitted sources, verification policies, and trusted signers.
- Platform operator: Supplies OCI registries, credentials, and trust facilities.
- Model owner: Defines permitted artifact use and distribution.
- Provider maintainer: Supports and documents how the provider consumes controlled artifacts and any limitations.

## Product requirements

- Every model-deployment consumer must have a supported way to obtain weights, runtime images, and required files, including model configuration and tokenizers, from controlled OCI storage. Public-service protocols may remain alternatives, but public services must not be required.
- Direct retrieval, local staging/import, and local compatibility services are allowed. Disconnected sites must have all required artifacts and integration dependencies locally. Retrieval failures must not trigger an unapproved fallback to public sources.
- Maintainers must be able to inspect source references and immutable content identities for the artifacts actually used. A mutable tag or model name alone cannot identify deployed contents.
- Artifacts must pass integrity and trusted-signature verification before use. Integrity failures or missing, invalid, or untrusted signatures must block deployment or update with those artifacts. Local integration must preserve verifiable artifact identity and enforce the same checks.
- Retrieval uses configured credentials without exposing them in diagnostics. Authorized maintainers must be able to distinguish source, access, missing-artifact, and verification failures under CAP-03/CAP-12.

Thalamus integrates artifact consumption and verification. General-purpose registries and signing/key-management platforms are outside its scope.

## Relationship to CAP-06 and current evidence

CAP-05 covers consumption; [CAP-06](CAP06_model_packaging_and_distribution.md) covers complete ModelPack/OCM releases, dependencies, and SBOMs. Verified local import precedes Thalamus extraction. OCM signatures may establish authenticity if they bind consumed contents and verification remains traceable through extraction/preparation. Formats/versions and verification contracts remain TBD; OCI compliance alone proves neither completeness nor authenticity.

The current model interface accepts Hugging Face weight references and configurable runtime images. The documented OCM/local compatibility-service experiment demonstrates another way to deliver weights. It does not establish production-ready ModelPack support or complete signature enforcement.

## Remaining decisions

Open decisions: OCI/package versions, references/provenance, signature coverage, trust configuration, signing ownership, key rotation/revocation, cached verification, running-deployment effects, and large-model retrieval/failure/recovery.

**Sources:** [Product artifact-storage boundary](thalamus_product.md#what-the-surrounding-platform-provides), [disconnected scenario](thalamus_product.md#2-standalone-disconnected-inference), [artifact-distribution experiment](../../website/ipcei-cis-workshop-2026/ocm-model-weights.md), [responsibility-boundary analysis](../../maks_explore_prime/obsidian/10%20Architecture/System%20responsibility%20boundary.md), and [ModelPack](https://modelpack.org/).
