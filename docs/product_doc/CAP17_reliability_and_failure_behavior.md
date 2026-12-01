# CAP-17: Reliability and failure behavior

> **Status:** Draft for review. Support-level labels, configurable timeouts, supported cancellation, no internal inference retries, graceful handling of planned changes, and automatic recovery where possible are confirmed needs. Detailed guarantees remain TBD; high availability is outside current product scope.

## Purpose and scope

Inference users receive understandable outcomes when a model, provider, remote instance, or required dependency fails. Operators can identify affected functions and restore service without weakening access, accounting, or data-perimeter controls.

This capability applies to scenarios 1-4. Thalamus coordinates service behavior. Infrastructure operators and provider maintainers remain responsible for their own recovery. Cross-instance failover, model substitution, and disaster recovery are not product commitments.

## Responsibilities

| Role | Responsibility |
|---|---|
| Service operator | Configures timeouts and support-level labels, coordinates service recovery, and investigates persistent failures. |
| Model maintainer | Resolves model-deployment issues and coordinates planned lifecycle changes. |
| Platform operator | Restores failed infrastructure and surrounding services. |
| Provider maintainer | Addresses provider defects and documents cancellation, shutdown, and recovery limitations. |
| Inference user | Handles reported failures and decides whether to retry through the application or user-side harness. |

## Product requirements

### Support level and failure visibility

Operators must be able to label deployments by intended support level, such as limited/test or production-supported use. Permitted users must be able to inspect the labels through CAP-01. Support labels provide no measured availability or performance guarantee and remain distinct from CAP-09 isolation or certification labels.

Deployment readiness must not imply end-to-end inference reliability. Known failures must identify the affected model, component, connection, or dependency within the recipient's permissions, using CAP-12 diagnostics and CAP-02/CAP-07 error contracts.

A model or remote-connection failure must not by itself disable unrelated offerings. Shared-dependency failures may affect multiple offerings, and that scope must be visible. Catalog staleness and serving availability remain distinct under CAP-01.

### Timeouts, cancellation, and retries

Operators must be able to configure request timeouts. Requests must support cancellation where the agreed OpenAI-compatible or Anthropic-compatible REST interaction and selected provider allow it. Timeout controls and cancellation behavior remain TBD.

Timeouts, cancellations, and interrupted streams must not be reported as successful completion. Cancellation or connection loss does not prove that local or remote execution stopped immediately. Available usage and outcomes must be accounted for under CAP-10.

Thalamus must not retry inference requests internally or silently restart streams. The user application or harness decides whether to retry. A failed request may already have executed or consumed resources; exactly-once execution is not guaranteed. Operator reconciliation, catalog refresh, and dependency-recovery checks remain permitted.

### Planned changes and recovery

Planned model updates, deactivation, and remote-connection changes/removal should let admitted requests finish wherever possible. New requests must follow the updated lifecycle and access state. Graceful completion must preserve security and accounting controls. In-flight behavior and completion windows remain TBD.

Thalamus must recover automatically wherever possible once the affected service and required dependencies are usable. Recovery must preserve model selection, access policies, execution boundaries, and accounting continuity, without retrying failed inference requests. Failures needing intervention must remain visible to the responsible operator.

### Dependency failure rules

- If trusted authentication or authorization cannot be established, deny affected requests under CAP-08. Policies must not be relaxed to restore access.
- If internal accounting persistence fails, stop inference and expose the failure state under CAP-10. Automatic recovery requires restored accounting and must not bypass persistence or reset usage history.
- External observability or usage-export outages must not stop inference merely because delivery failed. CAP-12 governs telemetry and CAP-10 retains usage for external reporting retries.
- An unavailable model or remote instance must produce a clear failure, without selecting another model or instance or hiding a remote execution boundary.

Disconnected operation follows the same rules using dependencies within the site's permitted connectivity. Dependency failure does not justify a public-service fallback or unauthenticated operation.

## Observable acceptance outcomes

- Users can distinguish limited/test and production-supported offerings without interpreting the labels as SLA guarantees.
- Configured timeouts and supported cancellation produce understandable outcomes; interrupted streams are not reported as complete.
- Failed inference is not retried internally or redirected to another model or instance.
- Planned changes allow admitted requests to finish where possible without bypassing security or accounting requirements.
- Recoverable failures clear automatically when required capabilities return; unresolved failures remain diagnosable.
- Authorization failure denies access, accounting-persistence failure stops inference, and external observability/export failure alone does neither.

## Remaining decisions

Timeout scopes/defaults, cancellation propagation, in-flight handling during security or persistence failures, graceful-completion windows, recovery detection and criteria, policy-change timing, catalog freshness/propagation, and incomplete-usage accounting remain TBD with the related capabilities.

Support-label vocabulary and supported deployment combinations remain to be defined. High availability is TBD and outside current scope. Numeric SLAs, recovery-time/data-loss targets, automatic cross-instance failover, and disaster-recovery guarantees are not assumed.
