# CAP-03: Model lifecycle management

> **Status:** Draft for review. The need and lifecycle choices are confirmed. These requirements do not state implementation maturity or commit to a release.

## Purpose and scope

Maintainers declare, configure, activate/deactivate, and remove deployments through common Kubernetes management, inspecting state without managing each serving component. Scenarios 1-4 use local deployment authority; federation/distribution grants no remote control. Disconnected sites use local artifacts/dependencies under CAP-05/06/13.

## Responsibilities

| Role | Responsibility |
|---|---|
| Model maintainer | Configures deployments, manages lifecycle and deprecation notices, and investigates deployment state. |
| Service operator | Sets service policies, permitted configurations, and capacity allocations. |
| Provider maintainer | Supplies lifecycle support and documents supported configurations and limitations. |

Management permissions are separate from inference access under [CAP-08](CAP08_identity_and_access_policy_integration.md). Platform operators supply infrastructure and platform services; model maintainers manage individual models.

## Product requirements

- Maintainers must be able to select model artifacts, a supported provider, serving configuration, capacity, and client-facing identifiers within operator policies. Thalamus coordinates deployment and routing changes. CAP-04 and CAP-11 cover tuning and capacity controls. Invalid or unsupported settings must give maintainers enough information to correct them.
- Deployment configuration must include the maintainer-supplied TCU conversion factors required by CAP-10.
- Model weights are immutable within a deployment. Replacing the model or its artifact version requires a new deployment. Maintainers can still change supported runtime settings and aliases. Names follow CAP-01 and must identify the intended offering unambiguously.
- Deactivation stops new inference requests, withdraws the offering from discovery, and releases serving resources while retaining deployment configuration. Reactivation recreates those resources and republishes the offering once ready. Deactivation overrides scaling modes and prevents automatic resumption. CAP-11's automatic idle scale-to-zero keeps the offering published and resumes on authorized demand.
- Removal withdraws the offering, stops new inference requests, and cleans up serving resources without deleting shared service infrastructure. Maintainers must be able to tell whether cleanup has finished or needs intervention. Usage history is retained under CAP-10.
- Maintainers must be able to distinguish progress, readiness, deliberate inactivity, and failure. They must be able to see whether observations reflect the requested configuration and why a deployment is known to be unavailable. CAP-12 supplies protected diagnostics. Deployment readiness does not guarantee end-to-end inference success.
- Lifecycle changes must reach discovery and inference access. A published model remains discoverable with explicit status during a temporary serving failure under [CAP-01](CAP01_model_discovery.md).
- Maintainers must be able to publish deprecation status and an announced end date through discovery. These notices do not stop serving or automatically deactivate, withdraw, or remove the deployment. Maintainers take those actions explicitly.
- Updates, deactivation, and removal should let admitted requests finish where possible. New requests follow the effective lifecycle and access state, and security and accounting controls remain in force. [CAP-17](CAP17_reliability_and_failure_behavior.md) governs failure and recovery. Uninterrupted updates and rollback are not promised.

## Current implementation and gaps

The [Model CRD](../../website/reference/model-crd-api.md) and [native provider](../../website/concepts/backends/native/index.md) support the core lifecycle, immutable weights, replica-controlled activation, owned-resource cleanup, and observed readiness reasons. Admission accepts only native. Discovery currently lists only ready models and lacks deprecation/end dates. Coordinated request completion and verified cleanup completion are not established: deactivation reports zero desired replicas when deletion is requested, before termination is verified. External providers, offline artifacts, and durable usage require their respective capabilities.

Supporting evidence: [Model API analysis](../../maks_explore_prime/obsidian/10%20Architecture/Model%20API.md), [resource lifecycle analysis](../../maks_explore_prime/obsidian/10%20Architecture/Resource%20lifecycle.md), and [status analysis](../../maks_explore_prime/obsidian/10%20Architecture/Status%20and%20failure%20model.md). For current behavior, the [API definitions](../../api/v1alpha1/model_types.go), [lifecycle handling](../../internal/operator/model_controller.go), [status evaluation](../../internal/operator/model_status.go), and [discovery publication](../../internal/operator/resources/native/modellist_policy.go) take precedence over older analysis details.

## Remaining decisions

Update order and failure handling, time allowed for admitted requests to finish, lifecycle propagation timing, and confirmation of completed cleanup remain TBD with CAP-02, CAP-12, and CAP-17. Zero-downtime, rollback, and numeric completion guarantees are not specified.
