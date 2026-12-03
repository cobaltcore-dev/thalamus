# CAP-16: Confidential-processing integration

> **Status:** Draft for review. Conditional confidential-processing support, catalog visibility, and prohibition of unprotected fallback are confirmed needs. Attestation outcomes, supported profiles, and detailed guarantees remain TBD.

## Purpose and scope

Model owners and inference users can use confidential-processing profiles where the complete provider and platform chain can protect proprietary weights, sensitive inference data, or both. Thalamus integrates those facilities. Confidential processing depends on the deployment and is not automatic.

This capability is a security variant of scenarios 1-4. Enabling confidential hardware, providing the required Kubernetes/platform support, and labeling confidential-capable CPU/GPU hardware are outside Thalamus.

## Responsibilities

- Model owner: Defines required weight-protection and usage conditions.
- Service operator: Enables permitted confidential-processing profiles and their policies.
- Model maintainer: Configures deployments for a supported profile.
- Platform operator: Enables confidential infrastructure and supplies hardware labels, attestation, trust, and key facilities.
- Provider maintainer: Supports and documents the runtime integration and its protection limits.
- Inference user: Selects an offering whose advertised protection scope suits the submitted data.

## Product requirements

- Thalamus must allow confidential-processing configuration on supported end-to-end combinations. A profile must cover every component that handles its protected plaintext, including gateway/routing components where applicable. Hardware capability or encrypted transport alone is insufficient.
- Thalamus must support integration with the platform/provider attestation facilities the profile requires. Verification mechanisms, CPU/GPU evidence, and what Thalamus verifies or reports remain TBD. A separate Thalamus attestation service is not assumed.
- If required protection cannot be established, inference through the confidential offering must be prevented. It must not silently fall back to ordinary serving or another execution boundary. Re-verification and handling of in-flight requests remain TBD.
- Permitted discovery consumers must be able to inspect an offering's confidential-processing support and advertised protection scope under CAP-01. Configured support must not appear as verified attestation or certification. How evidence and verification state are represented remains TBD; they are distinct from CAP-09's informational isolation labels.

CAP-15 security policies and CAP-09 request-data isolation still apply. A remote profile's advertised protections do not prove that the entire federated request path is protected.

## Remaining decisions and evidence

The threat model, supported hardware/software profiles, and protection of weights versus inference data remain TBD. CPU/GPU attestation, verifier ownership, evidence, and key-release integration also need definition, along with catalog representation, re-verification, recovery, and handling of admitted requests.

The [confidential-computing analysis](../../maks_explore_prime/obsidian/10%20Architecture/Confidential%20computing.md) and [full-chain assessment](../../maks_explore_prime/obsidian/10%20Architecture/Confidential%20vLLM%20and%20llm-d%20deployment.md) identify dependencies and risks. They do not establish implemented or validated guarantees, and their technical proposals are not required designs.

**Sources:** [Product security variants](thalamus_product.md#cross-cutting-security-variants), [platform boundary](thalamus_product.md#what-the-surrounding-platform-provides), and [confidential-computing intentions](../../website/concepts/architecture.md#confidential-computing).
