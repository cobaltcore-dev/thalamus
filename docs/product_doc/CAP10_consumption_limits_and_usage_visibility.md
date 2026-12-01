# CAP-10: Consumption limits and usage visibility

> **Status:** Draft for review. These are confirmed needs; detailed quota synchronization and accounting rules remain TBD. They describe intended behavior, not current implementation or release commitments.

## Purpose and scope

Thalamus meters and persists per-user inference usage as raw token counts and normalized Thalamus Consumption Units (TCU). It enforces applicable consumption limits. Users inspect consumption and allowances and set personal quotas through the organization's primary usage/billing and quota system.

Thalamus supplies metering, persistence, and common integration capabilities. An external, organization-specific component exchanges data with the central system. Monetary billing and chargeback are outside Thalamus.

This capability applies to standalone, disconnected, and federated inference in scenarios 1-3. The platform manages infrastructure allocations and quotas separately from inference-service limits.

## Responsibilities

| Role | Responsibility |
|---|---|
| Service operator | Defines consumption limits, integration access, export policies, and retention settings. Operates and monitors accounting. |
| Model maintainer | Supplies the TCU conversion factors with each model deployment, within operator policies. |
| Platform operator | Supplies infrastructure allocations, infrastructure quotas, and storage facilities. |
| Inference user | Inspects usage and manages personal quotas through the organization's primary system, without changing other users' quotas or relaxing operator limits. |
| Provider maintainer | Supplies and documents runtime-reported usage information and its limitations. |
| External integration maintainer | Maintains the organization-specific usage/quota adapter, including translation and delivery retries. This responsibility is external and defines no new Thalamus permission role. |

## Product requirements

### Limits and user controls

Thalamus must support input- and output-token budgets, request-rate limits, and concurrency limits at site, tenant, and user scopes. Personal quotas apply alongside operator limits and cannot override or relax them.

Thalamus must cache quotas for enforcement. Parallel requests and usage reported after execution may cause small token-budget overruns. Once an allowance is known to be exhausted, subsequent admission must respect it. Enforcement rules and overrun tolerance remain TBD.

Users must be told clearly when a limit prevents inference. The common integration must let their primary organizational system show consumption, applicable limits, and remaining allowances. Thalamus provides no separate user-facing quota-management or billing interface.

### Metering and durable records

Thalamus must retain runtime-reported token counts and calculate TCU for each token type, including input and output. Each model deployment supplies conversion factors by token type. TCU equals the reported token count multiplied by its factor.

TCU is a factor-based consumption measure for comparing compute-intensive and lightweight models. It does not measure actual compute time or monetary value. The organization's billing system can apply a static currency factor to TCU; this conversion remains outside Thalamus.

Thalamus must persist raw counts and TCU in full per-request records and provide totals by user, tenant where available, and model. Records must identify the deployment and factors used so historical TCU remains explainable after configuration changes. Missing or incomplete usage must not appear as verified zero consumption.

Records must retain identity attribution, model/source identity, timing, request outcome, reported usage, and correlation information for reconciliation. They exclude prompts, responses, and credentials. Exact fields and accounting for failed, cancelled, retried, or incompletely reported requests remain TBD.

Records and accounting continuity must survive restarts, model removal, and renaming for a configurable retention period. Quota-period resets must not erase usage history.

Internal persistence failure must stop inference and put Thalamus in an observable failure state. Detection, in-flight request/stream handling, and recovery criteria remain TBD with CAP-17.

### Common interface and external integration

Thalamus must expose a protected, documented REST API for accounting facts, including raw counts and TCU by token type. It is intended for internal access by the authorized customer-managed counting/quota component, not direct inference-user access. Exposure and access controls remain integration decisions. The common integration must also let this component supply centrally managed quotas.

The external component handles system-specific formats, delivery, and retries. If reporting fails, persisted records remain available for later retrieval. No particular central system, adapter, or exactly-once delivery mechanism is prescribed.

Integration access must protect user/tenant information. Accounting-retrieval and quota-update permissions require an integration contract; [CAP-08](CAP08_identity_and_access_policy_integration.md) invocation permission does not grant them.

Disconnected sites must have locally available accounting storage and quota dependencies within permitted connectivity, without continuous public-internet dependence.

### TODO: Central quota synchronization

The product owner and integration stakeholders must define how centrally managed quotas reach Thalamus and stay consistent with cached enforcement. This integration is required.

Decisions must cover ownership and precedence, update permissions, scopes and periods, refresh/freshness, changes and resets, identity mapping, and central-system/adapter outages. Indefinitely stale quotas are not assumed acceptable. Integration design must define API representation and synchronization mechanisms.

### Federated accounting

The serving runtime must forward usage toward the calling router/client. Each Thalamus instance must persist the same raw counts and TCU it forwards, with token types and conversion factors for reconciliation across runtime, router, and organizational records. CAP-02/CAP-07 integration must define inference-response accounting extensions without exposing the internal accounting API to inference users.

Records must carry cross-instance correlation information linking the same inference activity to each instance's local identity attribution. Local and remote identities may differ. Multiple boundary records must not imply multiple billable executions.

Local and remote limits remain independent under [CAP-07](CAP07_federated_inference_access.md); quota balances need not be synchronized. Missing remote usage, interrupted streams, retries, and duplicate delivery remain TBD.

## Observable acceptance outcomes

- Token budgets, request-rate limits, and concurrency limits constrain consumption; personal quotas cannot relax operator limits.
- Users inspect usage and manage personal quotas through their organization's primary system, using an external integration with Thalamus.
- Model-deployment factors produce TCU separately for each token type. Raw counts, TCU, and the factors used remain available in per-request records and totals across restarts and model removal for the configured retention period.
- Internal persistence failure stops inference and produces a visible failure state; external reporting failures leave durable records available for retry.
- The authorized customer-managed integration can retrieve raw token counts and TCU through the internal REST API and supply centrally managed quotas. Inference users use the organization's primary system instead.
- Federated runtime and router records preserve matching raw counts, TCU, conversion context, and correlation information despite differing local and remote identities.

## Related capabilities and remaining decisions

- CAP-01 distinguishes advertised limits and pricing from personal allowances; CAP-02 defines usage-bearing responses and quota-denial outcomes. CAP-03 covers supplying TCU factors through model-deployment configuration.
- CAP-08 supplies trusted consumption identity; CAP-09 requires per-user quotas for shared serving. CAP-12 covers accounting diagnostics, CAP-15 data protection, and CAP-17 failure and recovery behavior.
- TCU-based quotas, factor validation and changes, missing-factor handling, token-type coverage, precision/rounding, accounting fields, retention settings, aggregation/retrieval rules, reporting completeness, overrun tolerance, and federated reconciliation remain TBD alongside quota synchronization. Currency conversion and billing-system implementation remain outside Thalamus.
