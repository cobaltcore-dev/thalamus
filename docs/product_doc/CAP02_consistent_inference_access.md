# CAP-02: Consistent inference access

> **Status:** Draft for review. Common access, the operations below, and streaming are confirmed needs. Requirements do not describe implementation/test maturity or release commitments.

## Purpose and intended outcome

Users invoke published offerings through one documented interface, selecting a model and supported API format without provider/deployment endpoints. The same contract covers local inference and permitted [CAP-07 remote offerings](CAP07_federated_inference_access.md), preserving [CAP-01 execution boundaries](CAP01_model_discovery.md). Generation supports incremental streamed output.

## Scope and product boundaries

Scenarios 1-3. Local inference works independently of federation; disconnected operation uses models/dependencies within permitted connectivity, without public internet or a continuously reachable central inference service.

CAP-01 handles discovery/naming, CAP-03 deployment/lifecycle, and CAP-07 remote connections, catalog acquisition/selection, authentication, and forwarding. Thalamus uses serving providers, not a new inference engine. Consumption permissions grant no administration rights.

Application prompts/context, retrieval, tool execution, moderation, guardrails, and provider-hosted application tools are outside scope. Smart model selection, spillover, substitution, and cross-instance failover are not commitments; CAP-17 governs recovery.

## Roles and responsibilities

| Role | Responsibility in this capability |
|---|---|
| Inference user | Selects a permitted model and supported operation, supplies inputs and parameters, and handles complete or streamed responses and errors. |
| Service operator | Configures and operates the common endpoint and applies access, consumption, and execution-boundary policies using platform facilities. |
| Model maintainer | Configures serving capabilities and limits within operator policies and supplies offering information for discovery and invocation. |
| Provider maintainer | Supplies supported serving interactions and documents API compatibility, model-dependent features, and limitations. |
| Platform operator | Supplies network connectivity, identity, transport security, and observability facilities for the inference service. |

Remote roles retain deployment/service authority.

## Product requirements

### 1. Common endpoint and explicit model selection

Users must select a published identifier through the common endpoint without engine addresses, replicas, provider deployment names, or remote endpoints. [CAP-01 naming](CAP01_model_discovery.md#4-model-identifiers-and-naming) must resolve it unambiguously: local names are unprefixed, remote names connection-prefixed. Aliases select existing offerings, not new deployments/downloads. Thalamus must preserve the selection without silent model/instance substitution; replica selection stays internal.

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

All listed operations are required product scope, regardless of implementation/test coverage. Thalamus must enable them through suitable models/configurations; an offering advertises only what it supports.

`GET /v1/models` is the OpenAI-compatible discovery entry point governed by CAP-01's catalog contract.

Other OpenAI or Anthropic endpoints require an explicit scope decision. API-format labels and integrated-engine capabilities do not extend this operation scope automatically.

### 3. API compatibility and model-specific limitations

Users must be able to use documented compatible HTTP clients and OpenAI/Anthropic libraries with the Thalamus endpoint and credentials, without per-provider client integration. Contracts must define versions, request/response structures, parameters/headers, stream events, errors, and extensions. Standard meanings/types must be preserved; unsupported or provider-specific features must be explicit.

Formats are not interchangeable, and each offering need not support both. Cross-format translation is not assumed and is excluded by CAP-07. Providers must document model-dependent modalities, tool-call generation, structured output, and context/output limits through CAP-01. Supported inputs/parameters must retain their meaning; unsupported requests must fail clearly.

Reranking/tokenizer contracts are not OpenAI/Anthropic standard operations. `/v1/rerank` and `/v2/rerank` need separate defined meanings and compatibility rules. Integration details refine, not reduce, the required operation scope; full upstream parity and identical provider behavior are not assumed.

### 4. Complete and streamed responses

Users must be able to choose complete or streamed generation with the selected API's controls. Streams must deliver incremental output in that contract, preserve structured content such as tool calls, and distinguish partial output, completion, and failure. Incompatible text streams cannot replace API events.

Pre-response failures and stream interruptions must be distinguishable. Partial/interrupted output must not appear complete or silently continue through another model/instance. Streaming is not assumed for embeddings, reranking, or tokenizer operations. Event coverage, cancellation, timeouts, and in-flight handling remain TBD with CAP-17.

### 5. Access, consumption, and execution-boundary policies

Local authorization must precede admission/forwarding; remote authorization remains independent. Discovery, retained/deprecated entries, and shared remote credentials grant no invocation rights or availability guarantee. CAP-08 governs identity/permissions, CAP-15 platform-backed transport and execution boundaries, and CAP-10 enforced limits and accounting. Common access alone proves neither sovereignty nor confidential processing.

Users must receive understandable quota denials and contract-supplied usage information. Missing usage must not appear as verified zero consumption; durable accounting belongs to CAP-10.

### 6. Understandable invocation outcomes

Successful responses to supported, authorized requests must follow the selected interaction's meaning and format. Failures must be understandable within the caller's permissions.

Users must be able to distinguish invalid requests; unknown/withdrawn or temporarily unavailable models; unsupported operations/formats/features/inputs; authentication/access denials; consumption-limit denials; serving/connection/remote-service failures; and pre-response failure versus stream interruption.

Errors must follow the API contract and recipient permissions, without secrets, protected configuration, or sensitive internals. CAP-12 provides protected model/service-boundary diagnostics. Unsupported paths must not expose engine administration or unrelated interfaces. Status codes, envelopes, disclosure, and mappings remain TBD with CAP-08/CAP-17.

CAP-01 conveys deprecation and announced end dates. Both are informational under CAP-03 and do not automatically stop invocation. Request handling during CAP-11 idle resumption remains TBD.

## Related capabilities and remaining decisions

Open decisions: API versions and field/header/event coverage; extensions; reranking/tokenizer contracts; client compatibility; errors; activation, withdrawal, update, and resumption request handling. [CAP-01](CAP01_model_discovery.md) and [CAP-07](CAP07_federated_inference_access.md) must preserve the same discovery/inference contract. CAP-11 handles replica capacity; CAP-17 handles timeouts, cancellation, failure/recovery, and service objectives.
