# CAP-01: Model discovery

> **Status:** Draft for review. Confirmed need; schema and field requirements remain TBD. Requirements do not describe implementation maturity or release commitments.

## Purpose and intended outcome

Users discover and select offerings through a shared local/federated catalog without knowing deployment details. They can inspect interactions, limits, execution boundaries, and known status. The runtime and independently operable [CAP-07 router](CAP07_federated_inference_access.md) use the same catalog contract.

## Scope and product boundaries

Scenarios 1-3. Local discovery works without federation, public internet, or a continuously reachable central catalog. CAP-07 handles remote acquisition, selection/publication, authentication, and forwarding.

Discovery grants no deployment, artifact-transfer, scaling, or administrative authority. Smart model routing, spillover, substitution, cross-instance balancing/failover, and external asset/application catalogs are outside scope. Equivalent offerings do not imply fallback. Catalog storage, topology, Kubernetes schemas, and JSON formats are architecture decisions.

## Roles and responsibilities

| Role | Responsibility in this capability |
|---|---|
| Inference user | Discovers permitted offerings, inspects their information and status, and selects an identifier and interaction appropriate to the inputs and execution boundary. |
| Model maintainer | Supplies model and deployment metadata, manages local publication or remote-model selection within operator policies, and investigates missing information or unavailable models. |
| Service operator | Sets discovery, access, naming, and publication policies and monitors catalog quality and availability. Remote connection and refresh configuration belongs to CAP-07. |
| Provider maintainer | Supplies model information and observed serving state, documenting what the provider can report reliably. |
| Platform operator | Supplies identity, security, and observability facilities for protected discovery and diagnostics. |

Remote roles retain authority over their metadata, deployments, and policies.

## Product requirements

### 1. Common discovery and selection

Users must receive a machine-readable catalog of permitted, published offerings, with usable identifiers, supported interactions, and known status. Local/federated interpretation must be consistent and preserve source distinctions. Users need no engine endpoint or remote credential to select an offering; CAP-02/CAP-07 handle invocation.

### 2. Compatibility and catalog enrichment

Thalamus must preserve OpenAI-compatible `/v1/models` discovery under CAP-02 and provide the additional information required here. Enrichment must preserve standard field meanings/types and work for basic clients without requiring extension support. Enriched clients must distinguish availability, permissions, and execution boundaries.

OpenAI conventions and Gateway API Inference Extension are references, not the complete catalog contract. Architecture must choose additional JSON properties or a separate representation and validate compatibility, including clients that reject unknown properties. Successful parsing alone does not establish extension support.

### 3. Model information

The catalog must be able to convey these categories for local and remote offerings. Required and optional fields remain to be defined.

| Information category | Information the catalog must be able to convey |
|---|---|
| Identity | Client-facing identifier, model identity, version, and owner or origin. Ownership/origin must be distinguishable from the Thalamus serving provider and source connection. |
| Capabilities | The offering's supported interactions, such as text generation, embeddings, vision, and tool calling. These must match the exposed interface; CAP-02 defines the required product operation scope. |
| Limits | Applicable context-window and maximum output-token limits. |
| Invocation | Invocation information through the common interface, supported API formats and operations, and streaming support. Users do not configure the underlying deployment endpoint. |
| Commercial and service details | Pricing where applicable, availability information, and advertised rate limits. Advertised limits are not the caller's remaining quota. |
| Deprecation | Deprecation status and the offering's announced end date. |
| Execution context | Local or remote execution, the source connection for federated offerings, and the advertised execution/data boundary. |
| Protection and support | Sharing/isolation labels under CAP-09, confidential-processing support and scope under CAP-16, and informational support-level labels under CAP-17. Labels are not proof of verified protection or an SLA. |
| Information freshness | Whether information is current or retained after failed retrieval, the last successful retrieval, and known source or connection status. |

Metadata must match the exposed offering, not unused capabilities of the underlying model. Unknown, missing, or invalid information must be explicit, never interpreted as verified capability, unlimited capacity, zero pricing, or current availability. Validation, authority/overrides, required fields, and consequences of incomplete metadata remain TBD.

### 4. Model identifiers and naming

Runtime identifiers are unprefixed and assumed conflict-free, including aliases. Several aliases may identify one offering; each must select it unambiguously. Aliases imply neither separate deployments nor different versions. Current uniqueness enforcement is not claimed.

CAP-07 combines each connection prefix with the runtime identifier. Remote names must distinguish sources and avoid local/remote collisions. Source connection and execution boundary remain separate from model identity/owner; the same underlying name must not silently select another instance.

Prefix syntax, escaping, alias representation, collision validation, and compatibility after identifier/prefix changes remain TBD.

### 5. Publication, visibility, and permissions

Users must see only locally permitted offerings/metadata. Discovery, invocation, and management permissions are separate; a listing grants no access or publication/deployment rights. Retained metadata must not override withdrawn publication or discovery permission. CAP-08 defines policy evaluation and presentation of visible but non-invocable offerings. Credentials and protected configuration/operational details must not be disclosed.

CAP-07 loads remote catalogs automatically. Maintainer-managed allowlists/denylists control publication; neither list means all retrieved offerings propagate with their prefix, subject to policies. Denylist entries take precedence. Retrieval credentials grant no local user rights, and excluded models must not be published.

### 6. Availability, freshness, and lifecycle

Discovery must distinguish availability, publication, invocation permission, freshness, and connection status. Temporarily unavailable published offerings remain visible with explicit status; unknown availability must not appear ready or confirmed unavailable. Readiness does not guarantee request success, capacity, or remaining allowance.

Failed remote retrieval retains the last successful catalog with stale status and latest known connection state, subject to current policies. Operators must see the last successful retrieval separately from the latest refresh outcome. Retrieval failure is neither an empty catalog nor proof of inference failure, and must not withdraw unrelated offerings.

A successful refresh confirming removal must withdraw the offering and expose the loss of selected models to maintainers under CAP-07. An older catalog cannot keep it listed as temporarily unavailable. Historical retention/reactivation, freshness thresholds, and propagation guarantees remain TBD.

Discovery must reflect CAP-03 lifecycle changes: temporary failures retain published entries; deliberate deactivation/removal withdraw them. Recovery must not silently change identifiers. Propagation timing remains TBD.

Under [CAP-11](CAP11_capacity_management_and_efficient_serving.md), automatically scaled-to-zero offerings remain published with explicit idle status and support demand-triggered resumption. Idle or resuming status must not appear as ready. Deliberate CAP-03 deactivation withdraws the offering and prevents automatic resumption.

Maintainers must be able to announce deprecation and an end date within operator policies. Both must be visible for permitted local/remote offerings and preserved by CAP-07 so users can plan migration. They are informational under CAP-03: neither deprecation nor reaching the date automatically stops or withdraws serving. Date representation remains TBD.

### 7. Execution boundaries and operational visibility

Users must see local/remote execution boundaries before selection. A combined catalog, prefix, or label cannot override policies or prove compliance, confidential processing, or permission to submit restricted data. CAP-08/CAP-15 enforce invocation restrictions.

CAP-12 diagnostics must identify affected models/sources and explain unavailability, stale information, or invalid metadata within recipient permissions, without exposing credentials, prompts/context, or sensitive internals.

## Related capabilities and remaining decisions

Open decisions: schema/required fields; enrichment, versioning, and client compatibility; validation, metadata authority/overrides, and incomplete-information handling; naming syntax/collision checks; visible but non-invocable presentation; historical retention/reactivation; freshness and propagation timing. CAP-10 governs enforced quotas/accounting rather than advertised prices/limits; CAP-17 governs reliability rather than catalog observations.
