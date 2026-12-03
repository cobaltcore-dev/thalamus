# CAP-14: Provider extensibility

> **Status:** Draft for review. Provider extensibility and simultaneous multi-provider operation are confirmed needs. Providers must preserve shared product requirements; inference configuration and scaling capabilities may differ.

## Purpose and scope

A provider uses a model deployment configuration to manage an inference runtime. It supplies a serving destination, supported interactions, and observed state so Thalamus can publish usable inference through Gateway API. Each provider must enable at least one supported OpenAI-compatible or Anthropic-compatible REST interface under CAP-02.

Operators can choose serving stacks while keeping Thalamus's shared management, packaging, discovery, security, and accounting features. They can replace the native vLLM/llm-d stack in future or reuse an existing serving platform. KServe, NVIDIA Dynamo, and KAITO are candidate integrations; their support is not promised.

This capability applies to scenarios 1-4. Each site retains deployment authority. Thalamus delivers and maintains the native provider. Other teams maintain external providers.

## Responsibilities

- Provider maintainer: Develops, tests, maintains, and documents the provider, including compatibility, capabilities, and limitations.
- Service operator: Enables permitted providers and operates their service integration within site policies.
- Model maintainer: Selects an enabled provider for each deployment and configures its supported options.
- Platform operator: Supplies infrastructure and required platform-level provider prerequisites.

## Product requirements

- One Thalamus instance must support deployments using different providers simultaneously through common management and inference interfaces. Each deployment selects one provider. Users must not need a provider-specific endpoint.
- Providers must apply supported deployment configuration and report readiness, unavailability, failures, and serving destinations. Thalamus coordinates lifecycle and gateway publication under CAP-03. Providers handle runtime execution, internal scheduling, and optimization and need not copy the native stack's component layout.
- Thalamus remains responsible for packaging, controlled sourcing, common lifecycle/discovery, access/security policies, accounting, and diagnostics under the related capabilities. Provider integrations must support these features and must not bypass them. Package format stays common. Provider-specific configuration and compatibility requirements must be identified; a setup need not be portable unchanged.
- Supported REST formats, operations, streaming, tuning parameters, scaling modes, and hardware combinations must be documented and exposed where discovery or management requires them. Scaling and inference configuration may differ between providers. Unsupported selections must be rejected or produce an explicit, diagnosable failure. Features must not be silently dropped.
- Provider maintainers must supply evidence of compatibility for supported Thalamus/provider versions and deployment combinations. Evidence must cover declared inference interactions, lifecycle, gateway access, shared-feature integration, failure reporting, and cleanup. Exact conformance tests and acceptance criteria remain TBD.

CAP-13 covers provider installation and CAP-18 covers native-provider delivery. External-provider delivery, support for arbitrary gateways, and live migration between providers are not promised.

## Evidence and remaining decisions

The [provider](../../thalamus/hackathon.md) and [gateway](../../thalamus/docs/core-gateway-controller.md) concepts separate runtime management from publication. Nested `thalamus/` provider references exist, but controllers are scaffolds and documented gateway/API contracts differ. The main implementation supplies native; external-provider integration is not validated.

The [provider-strategy analysis](../../maks_explore_prime/obsidian/10%20Architecture/Serving%20provider%20strategy.md) describes the same boundary. Its rollback, hardware, and delivery proposals are not requirements here. Minimum integration details, capability representation, conformance criteria, provider-version compatibility, and provider switching remain TBD.

**Sources:** [Product provider responsibilities](thalamus_product.md#relationship-to-inference-engines-and-serving-platforms), [provider API concept](../../thalamus/api/v1alpha1/provider_types.go), and [model API concept](../../thalamus/api/v1alpha1/model_types.go).
