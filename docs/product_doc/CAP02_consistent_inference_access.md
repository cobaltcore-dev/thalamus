# CAP-02: Consistent inference access

> **Status:** Draft for review. Common inference access and streaming are confirmed needs. These requirements describe intended behavior, not implementation maturity, test coverage, technical architecture, or release commitments.

## Purpose and intended outcome

Inference users can invoke available models through a stable, standards-compatible interface without configuring endpoints for individual deployments or providers. Applications select a published model identifier and receive results in the requested, supported API format.

Thalamus provides OpenAI-compatible and Anthropic-compatible inference, embeddings, reranking, and tokenization. Applications can receive streamed generation responses and process or display output as it arrives.

The same user-facing contract applies to standalone local inference and to permitted remote offerings exposed through [CAP-07](CAP07_federated_inference_access.md). Common access must not conceal the execution boundary advertised by [CAP-01](CAP01_model_discovery.md).

## Scope and product boundaries

- CAP-02 defines the inference-user interface, supported operations, request/response compatibility, streaming, and invocation outcomes for scenarios 1-3.
- The operation scope includes OpenAI chat completions and Responses, Anthropic Messages, embeddings, reranking, tokenization, and detokenization. These are product requirements regardless of current implementation or test coverage.
- Models may differ in supported operations, input modalities, parameters, and API formats. Their capabilities and limits must be discoverable through CAP-01 and respected during invocation.
- Local inference access must work independently of federation. Disconnected inference must not require public internet access or a continuously reachable central inference service; required models and platform dependencies must be available within the deployment's permitted connectivity.
- CAP-07 owns remote connections, catalog acquisition, allowlist/denylist model selection, remote authentication, and forwarding. Its requests and responses follow this capability within the supported remote-model contract. CAP-07 does not translate between OpenAI and Anthropic formats.
- Model discovery and naming belong to CAP-01; model deployment and lifecycle management belong to CAP-03. Inference-use permissions do not grant model-management or service-administration rights.
- Thalamus supplies inference access through serving providers and does not implement a new inference engine. Replica selection and serving optimizations must not require users to address individual engine instances.
- Application prompt construction, context management, retrieval workflows, tool execution, moderation, and response guardrails are outside this capability. Supporting an API operation does not make its provider-hosted tools or application services part of Thalamus.
- This capability does not establish smart model selection, spillover, automatic model substitution, or cross-instance failover. Detailed recovery and performance guarantees belong to CAP-17.

## Roles and responsibilities

| Role | Responsibility in this capability |
|---|---|
| Inference user | Selects a permitted model and supported operation, supplies inputs and parameters, and handles complete or streamed responses and errors. |
| Service operator | Configures and operates the common endpoint and applies access, consumption, and execution-boundary policies using platform facilities. |
| Model maintainer | Configures serving capabilities and limits within operator policies and supplies offering information for discovery and invocation. |
| Provider maintainer | Supplies supported serving interactions and documents API compatibility, model-dependent features, and limitations. |
| Platform operator | Supplies network connectivity, identity, transport security, and observability facilities for the inference service. |

Remote maintainers and operators retain authority over their own deployments and services. Invocation through a local endpoint does not grant administrative rights at a remote instance.

## Product requirements

### 1. Common endpoint and explicit model selection

Inference users must be able to call a common endpoint and select a published model identifier in the request. They must not need the serving-engine address, replica, provider-specific deployment name, or remote endpoint.

The selected identifier must resolve unambiguously under [CAP-01's naming rules](CAP01_model_discovery.md#4-model-identifiers-and-naming). Local identifiers are unprefixed; remote offerings exposed by CAP-07 use connection-prefixed identifiers. Configured aliases select offerings for inference and do not request deployment or download of another model.

Thalamus must preserve the selected offering. Unknown, unsupported, denied, or unavailable selections must not silently route to another model or instance. Replica selection within that offering is internal to the service.

### 2. Supported operations

The common interface must provide these operations through offerings that support them. Compatibility must cover request and response meaning as well as the HTTP path.

| Operation | User outcome | Interface |
|---|---|---|
| Chat completions | Submit conversational messages and generation parameters; receive a complete or streamed completion. | OpenAI-compatible `POST /v1/chat/completions`. |
| Responses | Submit supported generation inputs; receive complete or streamed output. | OpenAI-compatible `POST /v1/responses`. |
| Messages | Submit conversational messages and supported generation parameters; receive complete or streamed message content. | Anthropic-compatible `POST /v1/messages`. |
| Embeddings | Submit supported inputs; receive model-produced embedding vectors. | OpenAI-compatible `POST /v1/embeddings`. |
| Reranking | Submit a query and candidate inputs; receive model-produced relevance scores and rankings. | `POST /v1/rerank` and `POST /v2/rerank`, using the agreed contract for each path. |
| Tokenization | Obtain a token representation of supported input using the selected model's tokenizer. | `POST /tokenize`, using the agreed model-tokenization contract. |
| Detokenization | Decode supplied token identifiers using the selected model's tokenizer. | `POST /detokenize`, using the agreed model-tokenization contract. |

Embeddings, reranking, tokenization, and detokenization are required product scope. Thalamus must enable them through suitable models and serving configurations without advertising them for generation-only models.

`GET /v1/models` is the OpenAI-compatible discovery entry point governed by CAP-01's catalog contract.

Other OpenAI or Anthropic endpoints require an explicit scope decision. API-format labels and integrated-engine capabilities do not extend this operation scope automatically.

### 3. API compatibility and model-specific limitations

Inference users must be able to use compatible HTTP clients and OpenAI or Anthropic client libraries under a documented compatibility contract. Users configure the Thalamus endpoint and credentials without a provider-specific client integration for each deployment.

For each supported format and operation, the contract must define request and response structures, parameters and headers, streaming events, errors, and version expectations. Standard fields must retain their meanings and types. Provider-specific extensions and unsupported features must be identified, not silently treated as portable.

Users must select a format supported by the offering. Support for both interfaces does not make the formats interchangeable or every offering invocable through both. Cross-format translation is not assumed by this capability and is explicitly excluded by CAP-07.

Model-dependent features, including input modalities, tool-call generation, structured output, context limits, and output limits, must be represented through CAP-01 and documented by the responsible provider integration. Thalamus must preserve supported features within the agreed contract and report unsupported requests without silently discarding meaningful inputs or parameters.

Reranking and tokenizer interactions require documented contracts; they are not designated as OpenAI or Anthropic standard operations. Integration work must define the meanings and compatibility relationship of `/v1/rerank` and `/v2/rerank`; path names alone do not establish them.

The integration contract must define exact API versions, field-level coverage, provider extensions, and client compatibility. It refines the required operation scope; current implementation and test coverage do not define or reduce that scope.

### 4. Complete and streamed responses

For supported generation interactions (chat completions, Responses, and Messages), users must be able to choose complete or streamed responses using the requested API's controls.

Streaming must deliver output incrementally. Events and completion behavior must follow the selected API contract and distinguish partial output, normal completion, and failure. Thalamus must not replace these formats with an incompatible text stream.

Supported structured content, such as generated tool-call data, must retain its meaning in streamed as well as complete responses. This does not require Thalamus to execute tools or supply application orchestration.

Failures before a response starts must be distinguishable from failures during streaming. Delivering partial content must not make a disconnected or failed stream appear complete. An interrupted stream must not silently continue through another model or instance.

Streaming is required for supported generation interactions, but not assumed for embeddings, reranking, or tokenizer operations. Event coverage, cancellation, timeouts, and in-flight handling remain to be specified with CAP-17.

### 5. Access, consumption, and execution-boundary policies

Inference requests must be subject to the configured authorization, consumption, and data-perimeter policies. A model's presence in discovery, including retained or deprecated entries, does not itself authorize invocation or guarantee availability.

Local authorization must apply before a request is admitted to a local model or forwarded to a remote offering. Remote service authorization remains independent under CAP-07. Access must not be granted merely because a shared remote credential would permit the request.

The service must use platform-provided identity and transport-security facilities within the agreed deployment profile. Detailed identity mechanisms and permission scopes belong to CAP-08; execution-boundary and transport-security policies belong to CAP-15. A common API does not independently establish confidential processing or sovereign operation.

Applicable consumption limits must be enforced and explained to users under CAP-10. Usage information supplied by the interaction contract must be exposed; missing information must not appear as verified zero consumption. Detailed quota accounting and billing-related persistence remain outside this capability.

### 6. Understandable invocation outcomes

A supported, authorized request must return the selected interaction's response meaning and format. Failures must be understandable within the caller's permissions.

Users must be able to distinguish relevant failure categories, including:

- Invalid request structure or parameters.
- An unknown or withdrawn model identifier.
- A known model that is temporarily unavailable.
- An unsupported operation, format, feature, or input for the selected offering.
- Access denial or authentication failure.
- A request prevented by an applicable consumption limit.
- A serving, connection, or remote-service failure.
- Failure before a response begins versus interruption of a streamed response.

Errors must follow the agreed API compatibility contract without revealing secrets, protected deployment configuration, or sensitive service internals. Operators must receive sufficient protected diagnostics to identify the affected model and responsible service boundary through CAP-12.

Unsupported paths must not become unrestricted access to the underlying engine's administrative or unrelated interfaces. Exact status codes, error envelopes, disclosure rules, and failure mappings belong to integration work with CAP-08 and CAP-17.

CAP-01 conveys deprecation and announced end dates. Deprecation does not mean current unavailability. Behavior at the end date remains a lifecycle and invocation decision with CAP-03.

## Observable acceptance outcomes

- A user can invoke two different permitted model offerings through the same service endpoint using their published identifiers, without configuring deployment or replica addresses.
- Appropriate model offerings accept OpenAI-compatible chat-completion and Responses requests and Anthropic-compatible Messages requests, returning responses in the selected contract.
- An embedding-capable offering returns embeddings; a reranking-capable offering returns relevance and ranking results through both agreed reranking paths; tokenizer-capable offerings expose tokenization and detokenization through their agreed contracts.
- A user can select complete or streamed responses for each supported generation interaction. Streamed output arrives incrementally, preserves supported content structures, and distinguishes completion from interruption.
- A compatible client can use the documented endpoint, credentials, and operation contract without a separate provider-specific integration for each offering.
- Unsupported operations, features, or parameters produce understandable failures rather than silent feature loss or substitution of another model.
- Configured access, consumption, and data-perimeter policies prevent disallowed invocation. Discovery visibility and shared remote credentials do not bypass those policies.
- Local inference works without federation or mandatory public-service connectivity. When federation is enabled, a permitted prefixed identifier selects the corresponding remote offering under CAP-07 without hiding its execution boundary.
- Unknown, withdrawn, unavailable, denied, and failed selections receive distinguishable outcomes within the caller's permissions; an interrupted stream is not reported as successful completion.

## Related capabilities and remaining decisions

| Capability | Relationship or decision still required |
|---|---|
| [CAP-01: Model discovery](CAP01_model_discovery.md) | Published identifiers, supported operations and limits, availability, deprecation/end dates, and execution-boundary metadata; discovery and inference compatibility must agree. |
| CAP-03: Model lifecycle management | Invocation during activation, deactivation, withdrawal, updates, and announced end dates. |
| [CAP-07: Federated inference access](CAP07_federated_inference_access.md) | Remote connections, model selection and publication, forwarding, independent authorization, and preservation of request/response and streaming contracts without cross-format translation. |
| CAP-08: Identity and access-policy integration | Authentication, model-invocation permissions, and permission-appropriate errors. |
| CAP-10: Consumption limits and usage visibility | Request/token/concurrency limits, usage information, and invocation outcomes when limits apply. |
| CAP-11: Capacity management and efficient serving | Serving capacity and replica selection without client knowledge of deployment details. |
| CAP-12: Monitoring and troubleshooting | Protected inference diagnostics, service signals, and attribution to the responsible model or service boundary. |
| CAP-15: Data-perimeter and security-policy control | Execution restrictions, transport security, and protection of inference inputs and operational information. |
| CAP-17: Reliability and failure behavior | Timeouts, retries, cancellation, interrupted streams, in-flight lifecycle changes, and measurable latency/availability objectives. |

The integration contract must define API versions, parameter and event coverage, provider extensions, reranking and tokenizer formats, client expectations, and error mappings. Complete upstream parity and identical provider behavior must not be assumed.
