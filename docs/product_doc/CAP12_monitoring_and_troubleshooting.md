# CAP-12: Monitoring and troubleshooting

> **Status:** Draft for review. These are confirmed needs; exact signals and integration contracts remain TBD. They describe intended behavior, not current implementation or release commitments.

## Purpose and scope

Service operators and model maintainers can observe all Thalamus components and identify deployment, provider, gateway, remote-connectivity, and accounting problems. Users receive understandable errors without confidential information being disclosed.

This capability applies to scenarios 1-4. Thalamus exposes diagnostic signals. The platform supplies collection, storage, access control, visualization, retention, and alerting. Thalamus includes no observability backend or mandatory dashboard product. Disconnected sites use facilities within permitted connectivity.

## Responsibilities

| Role | Responsibility |
|---|---|
| Service operator | Configures observability, monitors service health, and coordinates diagnosis. |
| Model maintainer | Investigates model deployment and availability issues. |
| Platform operator | Operates observability services, controls telemetry access, and diagnoses infrastructure problems. Kubernetes audit logging remains a platform responsibility. |
| Provider maintainer | Supplies and documents provider-specific signals, instrumentation support, and limitations. |

## Product requirements

### Coverage and configuration

Every Thalamus layer must expose relevant operational state and use OpenTelemetry wherever supported. Instrumentation gaps and provider limitations must be documented. Distributed tracing must be supported wherever possible; enabling it remains optional.

Operators must be able to enable or disable optional signals and set diagnostic verbosity per layer. Minimal request and Kubernetes-operator logs cannot be disabled or suppressed by verbosity or trace sampling.

### Logging and data protection

Thalamus components must support standard Kubernetes logging to stdout/stderr. Every inference request, including denials and failures, and every Thalamus Kubernetes-operator action must produce a minimal diagnostic record. Platform audit facilities record human Kubernetes administration; Thalamus supplies no separate audit system for those changes.

Logs must contain enough metadata to identify the affected component, request or resource, timing, and outcome. Correlation information must support investigation across components and, where supported, federated requests.

Logs, metrics, and traces must never contain prompts, context, responses, model weights, credentials, or other confidential content, at any verbosity. Only permitted diagnostic metadata may be exposed. Telemetry access and export must respect tenant permissions and data-perimeter policies. Invocation permission does not grant access to operational records.

### Monitoring signals

Thalamus must expose Prometheus-compatible metrics and diagnostic information covering:

- Service and model readiness, deployment failures, and lifecycle state.
- Request outcomes and latency, including streaming performance.
- Usage and quota denials, with usage signals consistent with CAP-10 accounting.
- Resource pressure and relevant capacity constraints, using provider/platform signals where required.
- Remote connection and catalog-refresh failures.
- Accounting-persistence failures and the resulting inference failure state.

Unknown or unsupported observations must not appear as confirmed healthy state or zero usage. Metrics, dimensions, timing measures, and provider coverage remain TBD. Operational metrics do not replace CAP-10's durable token/TCU records or provide a separate user-facing billing system.

### Troubleshooting and REST errors

Failed REST operations must explain the failure within the caller's permissions and API contract. Errors must distinguish request, authentication/authorization, quota, model-availability, serving, connectivity, and dependency failures where relevant. Known local and remote failures must be distinguishable without exposing protected internals.

Stream interruption must be distinguishable from completion under CAP-02. Correlation information should let authorized operators find the relevant logs and optional traces for a reported failure. REST integration contracts must define error formats and disclosure rules.

### Observability outages

External logging, monitoring, or tracing outages must not stop inference or relax access policies. Serving must not depend on optional telemetry. Loss, buffering, retry, and recovery behavior remain TBD. Mandatory log emission does not guarantee durable delivery to an external backend.

CAP-10 accounting-persistence failure must stop inference and produce an observable failure state. Disabling optional observability must not disable accounting.

## Observable acceptance outcomes

- Every inference request and Thalamus Kubernetes-operator action emits a minimal log, even with optional tracing and metrics disabled.
- No verbosity setting exposes confidential content through logs, metrics, traces, or user-facing errors.
- Operators can configure each layer and use documented metrics and diagnostics to identify the affected component and failure category.
- REST failures remain understandable and API-compatible; interrupted streams are not reported as successful completion.
- External observability outages do not prevent inference; internal accounting-persistence failure retains CAP-10's stop-serving behavior.

## Related capabilities and remaining decisions

CAP-01 and CAP-03 supply catalog/lifecycle state; CAP-02 and CAP-07 define inference and federation errors. CAP-08 governs consumption permissions, CAP-09 tenant visibility, CAP-10 durable accounting, CAP-15 data protection, and CAP-17 failure/recovery behavior.

Signal inventories, log fields, correlation and tracing coverage, default verbosity, configuration contracts, disclosure rules, and telemetry-loss behavior remain TBD. The platform retains telemetry and audits human actions.
