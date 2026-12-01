# CAP-07: Federated inference access

> **Status:** Draft for review. The high-level need is confirmed. These requirements describe intended behavior, not current implementation or release commitments.

Questions: Keep "remote" or just thalamus instance?
Bezeichnungen: Hackathon Gardener
Deployment / Rechte persönliche custom models, handling

## Purpose and intended outcome

Inference users can discover and invoke models from independently operated remote Thalamus instances through a common local interface. They select distinguishable model identifiers without configuring an endpoint or remote credential for each instance.

Federation aggregates inference access. Model execution and remote workload management remain outside this capability. Remote model maintainers retain deployment authority; remote service operators retain control of access, capacity, and operation.

Federation must make it explicit that invoking a remote model sends prompts, context, and other inference inputs beyond the local deployment perimeter.

## Scope and product boundaries

- Federation connects to remote Thalamus instances. Arbitrary third-party inference services and direct inference-engine connections are outside scope.
- The federated access component exposes OpenAI-compatible and Anthropic-compatible inference interfaces. A request is forwarded only when the selected remote model supports the requested API format and operation.
- Translation between OpenAI and Anthropic formats is outside scope. A model may support only one of the interfaces.
- Federation must be independently operable as a standalone component. Local serving must work without it. Integration with common discovery and inference is a product requirement; internal structure is a separate design decision.
- In a federated Thalamus deployment, users must be able to discover local and permitted remote models together and invoke them through the common interface, with their execution boundaries distinguishable.
- [CAP-01: Model discovery](CAP01_model_discovery.md) defines the shared catalog contract. CAP-07 supplies remote acquisition and refresh, model selection and publication, and inference forwarding, using that contract.
- Federation provides remote inference access without transferring weights, runtime images, or deployment parameters. It does not deploy or manage remote workloads, change remote deployment parameters, or grant remote administrative rights.
- Load balancing between instances serving the same model, smart model routing, automatic spillover, and automatic failover to another instance are out of scope.
- Inference-request and response caching belong to the inference runtime, if provided, and are outside this capability. Retaining catalog information for discovery is separate from inference caching.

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

Operators must be able to see configuration and connection-establishment failures. A configured connection must not be presented as proof of successful authentication, a current catalog, or working inference access.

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

The component must automatically retrieve each enabled connection's catalog and generate a dynamic federated catalog. Model-selection lists filter publication; acquisition remains automatic.

Catalog retrieval must occur:

- When an enabled connection is first configured or relevant connection configuration changes.
- At the interval configured for that connection.
- When the local service operator explicitly requests a refresh.

“On change” refers to local connection configuration changes. Remote catalog change notifications are not required; remote changes are discovered through subsequent successful refreshes.

Acquisition must supply the retrieval outcomes, freshness information, and known connection status required by [CAP-01](CAP01_model_discovery.md#6-availability-freshness-and-lifecycle). A failed retrieval must not be interpreted as a successfully retrieved empty catalog.

### 4. Model selection, publication, and naming

Remote catalogs must load automatically under section 3. Each connection must support optional allowlists and denylists managed by authorized local model maintainers within operator policies. Separate publication modes and per-model approval steps are not included.

| Selection configuration | Intended behavior |
|---|---|
| Neither list configured | Propagate retrieved models 1:1, preserving metadata and applying the connection prefix and policies. Newly discovered models propagate automatically. |
| Allowlist configured | Propagate only allowlisted models, including newly discovered models only if selected. |
| Denylist configured | Exclude denylisted models; other retrieved models propagate automatically. |
| Both lists configured | Propagate allowlisted models unless denylisted. The denylist takes precedence. |

Selection must be reapplied when the retrieved catalog or list configuration changes. Excluded models must not be published locally or accept new inference requests through the connection. Removing both lists restores 1:1 propagation under applicable policies. In-flight handling during selection changes remains a lifecycle decision with CAP-17.

Publication must respect [CAP-01's visibility and permission requirements](CAP01_model_discovery.md#5-publication-visibility-and-permissions). Unfiltered propagation does not bypass discovery, inference-access, or data-perimeter policies. Catalog visibility and permission to invoke a model remain distinct permissions.

Published offerings must use [CAP-01's model-identifier and naming rules](CAP01_model_discovery.md#4-model-identifiers-and-naming): router instances combine the configured connection prefix with the identifier supplied by a conflict-free linked runtime.

A published identifier must select its connection and remote model unambiguously. Forwarding must preserve that selection, even when another instance offers a model with the same underlying name.

Maintainers must be able to inspect retrieved models, selection configuration, and published offerings and determine whether selected remote models remain present and usable. A successful refresh confirming removal must withdraw the model from the current offering and show its loss to authorized maintainers. An earlier catalog must not keep a removed model advertised as available.

The integration contract must define prefix syntax and identifier representation under CAP-01, along with list representation and matching syntax. Compatibility when prefixes or remote identifiers change remains undecided.

### 5. Model information

Remote peers and federation must use the common catalog contract defined by [CAP-01](CAP01_model_discovery.md#3-model-information). CAP-01 defines identity, capabilities, limits, invocation, commercial/service details, execution context, and freshness information for both runtime and router.

CAP-07 must preserve this information when publishing remote offerings and add source-connection context for discovery and forwarding. Listing a capability does not commit CAP-07 to support its invocation.

Integration and technical architecture under CAP-01 must define the schema, required/optional fields, compatibility rules, and handling of missing or invalid metadata.

### 6. Inference forwarding

An authorized request using a federated model identifier must be forwarded to the corresponding remote Thalamus connection and model. The user must not need to configure that remote endpoint separately.

Forwarding must preserve request and response meaning within the agreed compatibility scope. It must not silently discard unsupported features or claim capabilities absent from the selected remote model. Unsupported formats or operations must fail clearly, without implicit cross-format conversion.

Streaming must be supported when the requested interaction and selected remote model support it. Exact OpenAI and Anthropic operation coverage and compatibility levels must be defined with CAP-02. An API-type selector does not establish complete compatibility with either API.

Local access and data-perimeter restrictions must be respected before forwarding. Remote execution must not become a means of bypassing restrictions that would otherwise prevent the request.

### 7. Availability and failure behavior

Catalog failures and temporary unavailability must follow [CAP-01's availability, freshness, and lifecycle requirements](CAP01_model_discovery.md#6-availability-freshness-and-lifecycle). Retain stale information and keep published, permitted offerings visible during temporary unavailability. Retained entries do not guarantee successful invocation; forwarding remains subject to applicable policies.

Errors must identify the failure and affected connection or model within the recipient's permissions. Users must be able to distinguish these categories:

- An unknown, removed, or unavailable selected model.
- An unsupported API format or operation.
- Local access denial versus remote authentication or authorization failure.
- Connection, trust-validation, or remote-service failure.
- A locally or remotely imposed consumption limit.
- Failure before a response begins versus interruption of an already-started streamed response.

Error messages must not reveal secrets or sensitive remote service internals. Operators must receive sufficient protected diagnostic information to identify the responsible service boundary through the platform's observability facilities.

A failed remote connection must not by itself withdraw unrelated catalogs or inference access. The service must not silently reroute failed requests, relax security policies, or report interrupted responses as complete.

Timeouts, retry behavior, in-flight request handling, recovery objectives, and measurable availability or performance guarantees require further specification with CAP-17.

### 8. Policies, consumption, and operational visibility

Federation must respect applicable local and independently enforced remote service policies. A local connection or model selection does not override remote model-owner conditions, authorization decisions, or consumption limits.

CAP-07 must expose relevant connection, catalog-refresh, model-publication, and forwarding failure information for monitoring and troubleshooting, without making prompts, context, or credentials part of routine diagnostic output.

CAP-10 must define federated usage attribution, quota accounting, billing-related information, and the relationship between local and remote limits. Synchronized cross-instance balances are not required, and complete remote usage information must not be assumed.

## Observable acceptance outcomes

- An operator can configure two remote Thalamus connections exposing the same model identifier, and users can distinguish and explicitly invoke each published offering through its prefixed identifier.
- With neither list configured, all retrieved models propagate automatically with connection prefixes and preserved metadata, within applicable policies; newly discovered models require no separate publication step.
- An authorized maintainer can restrict a connection's offering with an allowlist, exclude models with a denylist, and inspect the resulting selection. When a model appears in both lists, it is excluded.
- Catalog refreshes and selection changes update the published offering. Excluded models cannot accept new inference requests through that connection; removing both lists restores unfiltered propagation within applicable policies.
- Users can identify that a selected model executes remotely and which connection supplies it, without seeing remote credentials.
- A supported request reaches the selected remote model using the configured authentication mode. Local access denial prevents forwarding even when the configured remote API key would permit access.
- A request using an unsupported API format or operation fails clearly without cross-format translation or silent feature loss.
- A failed catalog refresh retains the last known information with visible freshness and status. A later successful refresh reflects confirmed model additions and removals.
- A failure at one remote connection is reported against that connection and does not automatically change the target, permissions, or availability of unrelated offerings.
- Federation can be operated as a standalone component, and ordinary local model serving does not depend on enabling it.

## Related capabilities and remaining decisions

| Capability | Relationship or decision still required |
|---|---|
| [CAP-01: Model discovery](CAP01_model_discovery.md) | Common discovery, catalog information, visibility, availability/freshness, and local/federated naming. Technical architecture defines the schema and required/optional fields; CAP-07 supplies remote acquisition, publication, and forwarding. |
| CAP-02: Consistent inference access | Supported OpenAI and Anthropic operations, compatibility levels, streaming behavior, and reporting of unsupported interactions. |
| CAP-08: Identity and access-policy integration | Connection and model-selection permissions, credential integration, and local/remote authorization. |
| CAP-10: Consumption limits and usage visibility | Federated usage attribution, accounting, applicable limits, and billing-related information. |
| CAP-12: Monitoring and troubleshooting | Required signals, diagnostic access, and protection of sensitive operational information. |
| CAP-15: Data-perimeter and security-policy control | Execution-boundary, egress, trust, retention, and audit requirements. |
| CAP-17: Reliability and failure behavior | Timeouts, retries, in-flight behavior on connection changes or removal, and measurable service objectives. |

Renaming, retention and reactivation of selections after remote model removal, in-flight handling during selection changes, and catalog-contract version compatibility remain open. This draft provides no guarantees for those undecided behaviors.
