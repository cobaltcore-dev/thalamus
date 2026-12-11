# CAP-07: Federated inference access

> **Status:** Draft for review. The high-level need is confirmed. These requirements describe intended behavior, not current implementation or release commitments.

## Purpose and intended outcome

Users discover and invoke remote Thalamus offerings through one local interface and distinguishable identifiers, without per-instance endpoints or remote credentials. Execution and deployment authority stay remote. Federation must disclose that prompts, context, and other inputs cross the local perimeter.

## Scope and product boundaries

Scenario 3. Federation must work as a standalone component; local serving must work without it. Combined deployments present local and permitted remote offerings together through [CAP-01's catalog](CAP01_model_discovery.md) and the common inference interface. Internal structure remains an architecture decision.

Connections are to Thalamus instances, not arbitrary third-party services or engine endpoints. Both OpenAI and Anthropic interfaces are exposed, but a model may support only one; cross-format translation is excluded. No weights, images, deployment parameters, or remote administrative authority are transferred.

Cross-instance balancing, smart model routing, spillover, and failover are outside scope. Runtime request/response caching, if provided, is separate from retained catalog information.

## Roles and responsibilities

| Role | Responsibility in this capability |
|---|---|
| Inference user | Discovers permitted models, selects a model and supported format, and submits inputs appropriate to the advertised remote execution boundary. |
| Local service operator | Configures connections, names and prefixes, trust, credentials, refresh intervals, and discovery/inference policies. Sets policies for maintainer-managed model selection and operates and troubleshoots federation. |
| Local model maintainer | Manages per-connection allowlists and denylists within operator policies, without authority over remote deployments. |
| Remote model maintainer | Manages remote deployments, model information, supported interactions, and availability. |
| Remote service operator | Controls remote catalog and inference access, credentials, policies, capacity, consumption limits, and operation. |
| Platform operator | Supplies permitted connectivity, identity, certificates, trust material, secret management, and observability services for the site. |

Inference-use permissions must not grant connection-management, model-publication, or remote administrative rights. Local and remote roles remain accountable for their own service boundaries.

## Product requirements

### 1. Remote service connections

The local service operator must be able to establish, inspect, update, disable, and remove connections to remote Thalamus instances.

Each connection must identify:

- The remote endpoint URL.
- The remote API type: OpenAI-compatible or Anthropic-compatible.
- A connection name and a unique endpoint prefix used to distinguish its models in the local catalog.
- Credentials for remote catalog retrieval.
- The inference authentication mode and, where applicable, configured inference credentials.
- Optional model-selection allowlist and denylist configuration, managed by authorized local model maintainers within operator policies.
- A configurable catalog refresh interval.
- Applicable local trust, discovery, inference access, and data-perimeter policies.

Operators must see configuration/connection failures. Configuration alone proves neither successful authentication, current catalog information, nor working inference.

Disabling or removing a connection must stop new inference forwarding through it. Removal must also withdraw its models from the current federated offering. In-flight handling remains a separate lifecycle decision.

### 2. Trust and authentication

Remote connections must use HTTPS and platform-provided certificate and security facilities to establish trust. Restoring connectivity must not silently bypass certificate validation or weaken execution-boundary policies.

Catalog retrieval must use operator-managed credentials dedicated to that purpose, independently of inference-user credentials. Retrieved entries inform local publication and access decisions; they do not grant every local user discovery or invocation rights.

The operator must be able to select either of these inference authentication modes per connection:

| Mode | Intended behavior |
|---|---|
| Passthrough | Forward the caller's applicable credentials to the selected remote instance, which decides whether to authorize the request. |
| Configured API key | Authenticate with an operator-managed API key. Operators may reuse catalog credentials or configure separate inference credentials. Users do not need to obtain or see the remote key. |

Local authorization applies in both modes. In particular, using a shared remote API key must not allow users to bypass local model-access policies. The remote instance independently enforces its own authorization and service policies.

Credentials must be protected using platform secret-management facilities and must not be exposed in model catalogs, user-facing errors, or routine diagnostic output. Passthrough credentials must be sent only to the selected, permitted remote instance.

Workload identities, short-lived service tokens, OAuth-based service authorization, and mutual TLS are possible future extensions. They are not initial requirements, and their behavior remains unspecified.

### 3. Catalog acquisition and refresh

The component must retrieve enabled catalogs automatically on initial/relevant local configuration changes, at each configured interval, and on operator-requested refresh. Selection lists filter publication, not acquisition. Remote notifications are not required; remote changes are detected by successful refreshes.

Acquisition must supply the retrieval outcomes, freshness information, and known connection status required by [CAP-01](CAP01_model_discovery.md#6-availability-freshness-and-lifecycle). A failed retrieval must not be interpreted as a successfully retrieved empty catalog.

### 4. Model selection, publication, and naming

Each connection must support maintainer-managed allowlists/denylists within operator policies. Separate publication modes and per-model approval steps are excluded.

| Selection configuration | Intended behavior |
|---|---|
| Neither list configured | Propagate retrieved models 1:1, preserving metadata and applying the connection prefix and policies. Newly discovered models propagate automatically. |
| Allowlist configured | Propagate only allowlisted models, including newly discovered models only if selected. |
| Denylist configured | Exclude denylisted models; other retrieved models propagate automatically. |
| Both lists configured | Propagate allowlisted models unless denylisted. The denylist takes precedence. |

Catalog/list changes must reapply selection. Excluded models must neither be published nor accept new requests through the connection. Removing both lists restores unfiltered propagation within [CAP-01 policies](CAP01_model_discovery.md#5-publication-visibility-and-permissions). Discovery, invocation, and data-perimeter permissions still apply independently. In-flight selection changes remain TBD with CAP-17.

Under [CAP-01 naming](CAP01_model_discovery.md#4-model-identifiers-and-naming), publication combines the connection prefix with a conflict-free runtime identifier. It must select the source/model unambiguously, including identical model names at different instances; forwarding must preserve that selection.

Maintainers must inspect retrieved models, selection, publication, and known presence/usability. Confirmed removal on successful refresh must withdraw the offering and show its loss; retained catalogs cannot keep it advertised. Prefix/identifier syntax, list representation/matching, and compatibility after renaming remain TBD.

### 5. Model information

Remote peers and federation use [CAP-01's model-information contract](CAP01_model_discovery.md#3-model-information), preserving identity, capabilities, limits, invocation, commercial/service information, deprecation, protection/support information, execution context, and freshness. Federation adds source context; catalog entries do not expand supported invocation scope. Schema, required fields, compatibility, and invalid/missing metadata handling remain TBD under CAP-01.

### 6. Inference forwarding

Forwarding must target the selected remote connection/model for supported, authorized requests, without per-user endpoint configuration. It must preserve request/response meaning and supported features; unsupported formats/operations fail clearly without implicit conversion or discarded inputs.

Streaming follows the interaction's CAP-02 contract where supported. Exact operation/compatibility coverage remains TBD; an API-type selector does not prove full compatibility. Local access and perimeter checks must precede forwarding.

### 7. Availability and failure behavior

Catalog failures and temporary unavailability must follow [CAP-01's availability, freshness, and lifecycle requirements](CAP01_model_discovery.md#6-availability-freshness-and-lifecycle). Retain stale information and keep published, permitted offerings visible during temporary unavailability. Retained entries do not guarantee successful invocation; forwarding remains subject to applicable policies.

Errors must identify the affected connection/model within recipient permissions, distinguishing unknown/removed/unavailable models, unsupported formats/operations, local versus remote authorization failures, connection/trust/service failures, local/remote limits, and pre-response failure versus stream interruption. Diagnostics must identify the responsible boundary without secrets or sensitive remote internals.

A failed connection must not withdraw unrelated offerings or cause silent rerouting, relaxed security, or false stream completion. CAP-17 governs retries, timeouts, in-flight handling, recovery, and service guarantees.

### 8. Policies, consumption, and operational visibility

Local and remote policies remain independent. Connection/selection cannot override remote model-owner conditions, authorization, or limits.

CAP-07 must expose connection, catalog-refresh, model-publication, and forwarding failures for troubleshooting. CAP-12 excludes confidential content from diagnostics at every verbosity.

CAP-10 defines federated attribution, accounting, billing information, and local/remote limits. Synchronized quota balances are not required; complete remote usage is not assumed.

## Related capabilities and remaining decisions

Open decisions: instance/connection terminology; personal-model permissions; naming/list syntax and renaming; selection retention/reactivation; catalog-version compatibility; in-flight changes/recovery under CAP-17; accounting under CAP-10. CAP-08's static-key decision must be reconciled with the API-key mode above. CAP-15 governs egress, trust, retention, and audit.
