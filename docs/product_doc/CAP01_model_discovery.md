# CAP-01: Model discovery

> **Status:** Draft for review. The high-level need is confirmed. These requirements describe intended behavior, not current implementation or release commitments. Technical architecture will define the catalog schema and its required and optional fields.

## Purpose and intended outcome

Inference users can discover and select models through their Thalamus instance without knowing deployment details. Before submitting a request, they can assess supported interactions, limits, execution boundaries, and known service status.

The local inference runtime and independently operable federation/router described in [CAP-07](CAP07_federated_inference_access.md) must share the discovery and catalog contract. Federated discovery presents permitted local and remote offerings together and identifies their execution locations and data boundaries.

Listing a model does not guarantee availability or authorize invocation. Published models permitted by discovery policies remain visible during temporary unavailability, with explicit status.

## Scope and product boundaries

- CAP-01 defines discovery, model-information needs, naming, visibility, and presentation of availability and catalog freshness for scenarios 1-3.
- Local discovery must work without enabling federation. In disconnected deployments, discovery must not require internet access or a continuously reachable central catalog.
- CAP-07 handles remote service connections, catalog acquisition and refresh, remote-model selection and publication, authentication, and inference forwarding. It uses CAP-01's catalog contract.
- Discovery does not deploy models, transfer model artifacts, alter serving capacity, or grant administrative authority over local or remote workloads.
- Spillover configuration, automatic model substitution, smart model routing, cross-instance load balancing, and automatic failover are out of scope for this capability. Publishing equivalent models does not establish a fallback relationship between them.
- External asset-catalog integration belongs to CAP-18. General-purpose asset registries and application-workflow catalogs are outside CAP-01.
- Catalog topology, storage, Kubernetes resource schemas, and JSON extension formats are technical architecture decisions.

## Roles and responsibilities

| Role | Responsibility in this capability |
|---|---|
| Inference user | Discovers permitted offerings, inspects their information and status, and selects an identifier and interaction appropriate to the inputs and execution boundary. |
| Model maintainer | Supplies model and deployment metadata, manages local publication or remote-model selection within operator policies, and investigates missing information or unavailable models. |
| Service operator | Sets discovery, access, naming, and publication policies and monitors catalog quality and availability. Remote connection and refresh configuration belongs to CAP-07. |
| Provider maintainer | Supplies model information and observed serving state, documenting what the provider can report reliably. |
| Platform operator | Supplies identity, security, and observability facilities for protected discovery and diagnostics. |

Remote maintainers and operators retain authority over their metadata, deployments, and service policies. Publishing remote information locally grants no authority to change remote deployments.

## Product requirements

### 1. Common discovery and selection

Inference users must be able to obtain a machine-readable catalog of published offerings permitted by their discovery policies. Each offering must have an identifier usable with the common inference interface, supported-interaction information, and known status.

The local runtime and CAP-07 router must interpret model information consistently under the agreed catalog contract. Federated catalogs must preserve the information needed to distinguish and select local and remote offerings.

Users must not need to configure a serving-engine endpoint or remote service credential to interpret the catalog or select a model. Invocation through the selected identifier belongs to CAP-02 and, for remote offerings, CAP-07.

### 2. Compatibility and catalog enrichment

Thalamus must preserve OpenAI-compatible discovery through `/v1/models` within the scope agreed with CAP-02. Discovery consumers must also be able to obtain the additional information required by this capability.

OpenAI model-list conventions and Kubernetes Gateway API Inference Extension work are reference points. Neither is designated as the complete enriched catalog contract for Thalamus.

Enrichment must preserve standard model-list field meanings and types. Basic OpenAI-compatible consumers must not need to understand Thalamus-specific metadata. Clients supporting the enriched contract must distinguish availability, permissions, and execution boundaries; parsing a response alone does not establish support for its extensions.

Technical architecture must decide whether enrichment uses additional `/v1/models` JSON properties or a separate compatible representation. It must define the extension format and compatibility rules and validate them against supported clients, including those that reject unknown properties. Adding JSON properties does not guarantee compatibility with every client.

### 3. Model information

The catalog must be able to convey these categories for local and remote offerings. Required and optional fields remain to be defined.

| Information category | Information the catalog must be able to convey |
|---|---|
| Identity | Client-facing identifier, model identity, version, and owner or origin. Ownership/origin must be distinguishable from the Thalamus serving provider and source connection. |
| Capabilities | Supported interactions such as text generation, embeddings, vision, and tool calling. Describing a capability does not commit Thalamus to support its invocation. |
| Limits | Applicable context-window and maximum output-token limits. |
| Invocation | Invocation information through the common interface, supported API formats and operations, and streaming support. Users do not configure the underlying deployment endpoint. |
| Commercial and service details | Pricing where applicable, availability information, and advertised rate limits. Advertised limits are not the caller's remaining quota. |
| Deprecation | Deprecation status and the offering's announced end date. |
| Execution context | Local or remote execution, the source connection for federated offerings, and the advertised execution/data boundary. |
| Information freshness | Whether information is current or retained after failed retrieval, the last successful retrieval, and known source or connection status. |

Metadata must describe what the published offering supports. For example, image processing must not be advertised when the exposed serving interface cannot handle images, even if the underlying model can.

Unknown facts must not appear as verified capabilities, unlimited capacity, zero pricing, or confirmed current availability. Missing or invalid metadata must be distinguishable from known values. Technical architecture and integration work must define representation, required/optional fields, validation, metadata authority and overrides, and consequences of incomplete information.

### 4. Model identifiers and naming

Client-facing identifiers within an inference runtime are unprefixed and assumed to be conflict-free, including aliases. Multiple aliases may identify one offering, but each identifier must select it unambiguously. An alias does not represent a separate deployment or prove a different model version.

Routing instances such as CAP-07 must combine the configured source-connection prefix with the linked runtime's identifier. Identical identifiers from different connections must remain distinguishable and individually selectable. Prefixed remote identifiers must not collide with one another or with local identifiers.

The catalog must identify the source connection and execution boundary separately from the underlying model identity or owner. A selected identifier must not silently select another instance because it offers a model with the same underlying name.

Integration and technical architecture must define prefix syntax, escaping, alias representation, collision validation, and compatibility when identifiers or prefixes change. This draft assumes conflict-free runtime identifiers without claiming that the current implementation enforces uniqueness.

### 5. Publication, visibility, and permissions

Inference users must see only offerings and metadata permitted by local discovery policies. Discovery permission, inference-use permission, and model-management permission remain distinct. A catalog entry must not be treated as an authorization grant, and inference permission must not grant publication or deployment rights.

Temporary unavailability alone must not hide a published offering permitted by discovery policies. Retained metadata must not keep an offering visible after publication or discovery permission is withdrawn.

For remote offerings, CAP-07 automatically loads catalogs and applies maintainer-managed allowlists and denylists to local publication. Without either list, all retrieved models propagate with their connection prefix, subject to applicable policies. With both lists, the denylist takes precedence. Operator-authenticated retrieval grants no discovery or invocation rights to local users, and excluded models must not become user offerings.

Details of identity integration, policy evaluation, and how discovery-visible but non-invocable models are presented require coordination with CAP-08. Discovery must not reveal credentials, protected deployment configuration, or operational details beyond the recipient's permissions.

### 6. Availability, freshness, and lifecycle

Discovery must distinguish model availability, publication, invocation permission, catalog freshness, and connection status. Temporarily unavailable offerings must have explicit status and must neither appear usable nor disappear solely because serving is not ready. Unknown availability must not appear as confirmed unavailability or readiness.

Observed availability does not guarantee that the next request will succeed. Deployment readiness alone does not establish end-to-end inference availability. Advertised limits and available model entries do not guarantee capacity or a caller's remaining allowance.

When remote retrieval fails, retain the last successfully retrieved information with a clear stale indication and latest known connection status, subject to publication and discovery policies. Authorized users and operators must be able to distinguish retained information from confirmed current availability. Operators must also see the last successful retrieval separately from the latest refresh outcome.

A failed retrieval must not be interpreted as a successfully retrieved empty catalog or as proof that inference is unavailable: catalog access and inference access can fail independently. A failure affecting one source must not by itself withdraw unrelated local or remote offerings.

A successful refresh confirming remote model removal must withdraw it from the current offering. An earlier catalog must not keep it listed as temporarily unavailable. Authorized maintainers must be able to see the loss of selected remote models under CAP-07. Historical retention, model-selection reactivation, freshness thresholds, and propagation-time guarantees remain to be specified.

Local model lifecycle changes must be reflected in discovery without confusing temporary loss of serving availability with removal or withdrawal. Detailed local publication and removal semantics require coordination with CAP-03.

Authorized model maintainers must be able to set deprecation status and an announced end date within service-operator policies. The catalog contract must carry both for local and remote offerings, and CAP-07 must preserve them when publishing remote models. Permitted discovery consumers must be able to inspect them and plan migration before an offering ends.

Deprecation and availability must remain distinct: a deprecated model may still serve inference. Technical architecture will define the date representation. Behavior at the end date, including withdrawal and invocation handling, remains to be specified with CAP-03 and CAP-02.

### 7. Execution boundaries and operational visibility

Users must be able to distinguish local from remote execution before selecting an offering. A combined catalog must not imply that remotely executed inference remains within the local deployment perimeter. Execution-boundary metadata does not independently prove compliance, confidential processing, or permission to submit restricted data.

Local discovery and data-perimeter policies apply to catalog presentation; inference-side enforcement belongs to the related access and security capabilities. A shared catalog or prefix must not override those policies.

Operators and maintainers must receive sufficient protected information to investigate unavailable offerings, stale sources, and incomplete or invalid metadata. Discovery errors and diagnostics must explain the affected model or source within the recipient's permissions without exposing credentials, prompts, context, or sensitive service internals. Detailed signals and diagnostic access belong to CAP-12.

## Observable acceptance outcomes

- A standalone runtime exposes its permitted, published offerings without requiring federation or public internet access.
- A permitted, published local model remains discoverable with explicit status during temporary unavailability, and its recovered state is reflected without silently changing its identifier.
- An authorized maintainer can set deprecation status and an end date; permitted discovery consumers can inspect both for a local offering and for a remote offering published through CAP-07, separately from current availability.
- A federated discovery consumer can distinguish a local offering and two remote offerings with the same underlying model name, select each remote offering through its connection-prefixed identifier, and identify the advertised execution boundary without seeing remote credentials.
- A consumer can inspect supported API formats, operations, relevant limits, and streaming information without mistaking missing metadata for a verified capability or unlimited capacity.
- Local and federated discovery use the same interpretation of enriched metadata. Supported OpenAI-compatible clients continue to obtain model lists without understanding Thalamus-specific extensions; compatibility is validated against the agreed client scope.
- Discovery policies prevent unauthorized metadata exposure, and discovery visibility does not itself authorize invocation or model management.
- A failed remote refresh retains previously published, permitted information with explicit staleness; a later successful refresh reflects confirmed additions and removals. Unrelated offerings remain discoverable.
- Selecting a named offering does not establish spillover, substitute another model or source, or hide a remote execution boundary.

## Related capabilities and remaining decisions

| Capability | Relationship or decision still required |
|---|---|
| CAP-02: Consistent inference access | OpenAI discovery compatibility scope, supported operations and client validation, and invocation failures for unavailable or unsupported selections. |
| CAP-03: Model lifecycle management | Local publication, deactivation, withdrawal, and propagation of lifecycle changes into discovery. |
| CAP-07: Federated inference access | Remote acquisition/refresh, allowlist/denylist selection and automatic publication, connection prefixes, authentication, and forwarding; CAP-01 defines the common catalog contract. |
| CAP-08: Identity and access-policy integration | Discovery and invocation permissions, metadata visibility, and representation of discovery-visible but non-invocable offerings. |
| CAP-10: Consumption limits and usage visibility | Advertised service limits and pricing versus enforced quotas, caller allowances, and billing-related information. |
| CAP-12: Monitoring and troubleshooting | Metadata quality, source freshness, availability diagnostics, and protected operational signals. |
| CAP-15: Data-perimeter and security-policy control | Execution-boundary metadata, discovery restrictions, and inference-side enforcement. |
| CAP-17: Reliability and failure behavior | Availability observations, freshness thresholds, propagation objectives, and source-failure behavior. |
| CAP-18: Ecosystem catalog integration | External consumption of catalog information; general-purpose catalog functions remain outside CAP-01. |

Technical architecture must define the shared schema, required and optional fields, enrichment, compatibility/versioning, metadata validation and authority, and naming representation. These decisions remain open.
