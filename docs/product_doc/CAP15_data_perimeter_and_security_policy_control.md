# CAP-15: Data-perimeter and security-policy control

> **Status:** Draft for review. Perimeter control, configured execution permissions, and authenticated encrypted transport on all network links are confirmed needs. Enforcement responsibilities and retention policies remain TBD.

## Purpose and scope

Service operators set policies for artifact access, inference execution, and operational data within the organization's chosen perimeter and model-owner conditions. Model maintainers configure deployments within those policies. Users can distinguish local from remote execution before submitting data.

This capability applies to scenarios 1-4. Each site is responsible for its own security. Thalamus alone cannot establish regulatory compliance, confidential processing, or protection from privileged infrastructure operators.

## Responsibilities

- Model owner: Defines model-protection, usage, and distribution conditions.
- Service operator: Defines service security policies and permitted execution boundaries.
- Model maintainer: Configures deployments within those policies and model-owner conditions.
- Platform operator: Supplies network, identity, key, secret, storage, and infrastructure security facilities.
- Provider maintainer: Supports required security integration and documents runtime protections and limitations.
- Inference user: Selects permitted offerings appropriate to the data. Users and applications remain responsible for data classification.

## Product requirements

- Discovery must identify local/remote execution and the advertised data boundary under CAP-01. Remote inference sends prompts and context beyond the local perimeter. Publication, authentication, or an isolation label does not independently authorize that transfer.
- Thalamus must enforce operator-configured user/tenant permissions for local models and remote connections before invocation or forwarding. Local and remote authorization are independent under CAP-08. Federation, provider changes, and failure recovery must not bypass policies. Prompt-content inspection and automatic data classification are not required.
- All service network communication must use authenticated encrypted transport. This includes user-facing access, inter-instance forwarding, internal service/runtime links, and connections to artifact, identity, accounting, and observability services. Unprotected fallback is prohibited. Failed peer authentication or transport protection must block the affected communication. Under CAP-12, an external observability outage alone must not stop inference. Trust profiles and implementation mechanisms remain TBD.
- Artifact sourcing, signatures, and distribution follow CAP-05/CAP-06 and model-owner conditions. Credentials must use platform-provided facilities and must not appear in catalogs, errors, or telemetry. Disconnected operation must use local dependencies without relaxing security requirements.
- CAP-09 governs cross-request data isolation. CAP-12 excludes prompts, context, responses, weights, and credentials from telemetry. Access to operational records is separately authorized. CAP-10's accounting retention rules do not grant permission to retain inference content.
- Authorized operators and maintainers must be able to identify known policy conflicts, denied operations, unsupported protections, and the affected execution boundary without exposing confidential data. Deployment readiness or an advertised label must not be presented as proof that all policies are enforced.

Thalamus must integrate platform/provider controls. Enforcement ownership for placement, egress, encryption at rest, and privileged access remains TBD; standalone Thalamus control systems are not assumed. CAP-16 covers confidential processing.

## Remaining decisions and evidence

Open decisions: policy attributes/precedence, placement/egress ownership, transport trust/credential lifecycle, encryption-at-rest coverage, inference/cache retention/deletion, audit, and operator access. CAP-17 must define admitted-request behavior on security-policy changes.

The [security analysis](../../maks_explore_prime/obsidian/10%20Architecture/Security%20and%20isolation.md) describes partial runtime hardening and platform dependencies. It does not establish a complete perimeter guarantee. The installation guide uses a plain-HTTP gateway example. Protected transport on all links is required here but has not been established in the current implementation.

**Sources:** [Product purpose](thalamus_product.md#why-thalamus-exists), [platform security boundary](thalamus_product.md#what-the-surrounding-platform-provides), [federated data boundary](thalamus_product.md#3-federated-inference-access), [installation guide](../../website/getting-started.md), and [project mission](../../CHARTER.md#1-mission).
