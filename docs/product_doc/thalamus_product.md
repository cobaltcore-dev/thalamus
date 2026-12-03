# Thalamus product specification

## Purpose

> **Status:** Draft for review. This specification proposes product responsibilities; it does not describe current implementation. Detailed integration contracts and enforcement responsibilities still need agreement.

### Why Thalamus exists

Thalamus lets organizations offer shared, self-hosted large language model (LLM) inference within infrastructure and a security perimeter they control. It manages model artifacts, deployments, request routing, and serving capacity, integrating with provider/platform isolation and security controls. Applications manage prompts and context.

### Intended value

Users discover and invoke models through documented OpenAI-compatible and Anthropic-compatible interfaces, within each offering's supported formats. Maintainers and operators use common Kubernetes-native management for deployment, readiness, discovery, and gateway publication.

Vendor neutrality means choice across supported models, hardware, and providers, not identical capabilities for every combination. Deployments include datacenters, sovereign clouds, and disconnected sites. Compliance, offline readiness, and confidentiality depend on the complete deployment.

### Relationship to inference engines and serving platforms

Thalamus manages models and inference access around existing serving technologies; execution, scheduling, and optimization stay with them.

| Technology | Role |
|---|---|
| vLLM | Inference engine and model server. |
| llm-d | Kubernetes-native distributed serving, including inference-aware routing. |
| NVIDIA Dynamo | Distributed execution, routing, cache reuse, and scaling; candidate external integration. |
| KServe / KAITO | Model-serving platform / Kubernetes AI workload operators; candidate external integrations. |

Thalamus supplies and maintains the native provider and its supported stack. External providers are maintained separately and are not required to operate Thalamus. Support must be established per provider; choosing one does not prove sovereignty or hardware compatibility.

## Terminology

| Term | Meaning |
|---|---|
| Inference engine | Software that executes a model, such as vLLM. |
| Provider | The integration that connects a serving backend to Thalamus's model-management and inference-service contract. It includes the serving stack, based on technologies such as llm-d, Dynamo, KServe, or KAITO. |
| Native provider | The provider delivered and maintained by the Thalamus team, together with its supported serving stack. The name does not imply that Thalamus develops the upstream components. |
| External provider | An additional provider maintained by another team, vendor, or contributor. |

## Roles

Roles define responsibilities, not an organizational structure. One person or team may hold several roles; each role may be shared.

### Inference user

Discovers and invokes permitted models through applications or clients without managing serving infrastructure. Consumption permissions grant no deployment or administrative rights.

### Model maintainer

Selects artifacts, configures deployments, and manages model lifecycle and availability, including externally fine-tuned models, within model-owner conditions and operator policies/capacity limits. Local maintainers configure publication of remote offerings; they cannot change remote deployments.

### Thalamus service operator

Installs, configures, updates, and operates an instance. Manages service health, policies, consumption limits, capacity allocations, providers, and remote connections, coordinating with model maintainers and platform operators.

### Platform operator

Supplies and operates Kubernetes, compute, networking, identity, artifact storage, security, and observability. Platform operation does not imply responsibility for individual models or inference policies.

### Model owner

Defines model rights, permitted use/distribution, and weight-protection requirements. May authorize deployment or distribution without operating the receiving site.

### Provider maintainer

Develops, tests, maintains, and documents a provider, including model, hardware, configuration, and Thalamus compatibility. The Thalamus team maintains the native provider; other teams, vendors, or contributors maintain external providers.

### Role coordination

Deployment, service-policy, and infrastructure authority are separately authorized. Holding one role grants no other role's authority. Each site retains control of its deployments, service, and infrastructure; federation and artifact distribution do not transfer that control.

Thalamus exposes readiness, capacity constraints, access restrictions, and failures. Organizations assign roles and define approval, capacity-request, escalation, and incident-response processes. Capability definitions specify permissions and integration details.

## Boundaries

### What Thalamus provides

Thalamus provides common lifecycle management, discovery, inference access, provider integration, and the native provider. CAP-06 defines complete ModelPack setups in signed OCM releases with SBOMs. External integration verifies/imports releases into local OCI storage; Thalamus prepares model contents for deployment.

### What the surrounding platform provides

The platform supplies these services; no vendor or product is prescribed.

| Area | Surrounding platform responsibility | Thalamus responsibility |
|---|---|---|
| Kubernetes and compute | Operate clusters, networking, compute capacity, accelerators, and drivers. | Deploy and manage inference workloads on supported infrastructure through the selected provider. |
| Identity and access | Supply identities, credentials, tenant context, and identity services; authorize Kubernetes administration. | Use Kubernetes administrative permissions and enforce REST discovery/inference policies under CAP-08. |
| Observability | Operate collection, storage, visualization, and alerting services for metrics, logs, and traces. | Expose relevant model-lifecycle, inference, and service-health signals for monitoring and troubleshooting. |
| Artifact storage | Operate registries and storage services for runtime images and model weights. | Integrate with controlled artifact sources and use the configured access credentials. |
| Security infrastructure | Supply certificates, secrets, keys, and infrastructure isolation facilities. | Use these facilities according to the service's security requirements. |
| Quotas and consumption limits | Supply allocated infrastructure capacity and infrastructure-level quotas. | Apply agreed inference-specific limits, such as request rate, concurrency, or token usage, and expose consumption data. |

Infrastructure quotas constrain workloads; inference quotas constrain service consumption. CAP-10 defines the latter and their integration. Thalamus integrates platform services; required/optional dependencies, compatibility, and failure behavior must be documented. Disconnected sites use local dependencies without continuous central-service access.

### What is outside the product boundary

Thalamus does not provide general-purpose Kubernetes, identity, observability, registry, or key-management platforms, a new inference engine, or external-provider maintenance. Release transport and general-purpose import are external; local registry availability is a platform prerequisite.

Training/fine-tuning and application functions, including prompts, context, retrieval, tool execution, filtering, moderation, and response guardrails, are outside scope. Supported externally fine-tuned models can be deployed under CAP-04. Provider features are not automatically Thalamus features.

Compliance, sovereignty, and confidential processing depend on infrastructure, artifacts, policies, and operational practices as well as Thalamus.

## Key scenarios

### 1. Standalone private-cloud inference

One instance provides shared inference within the organization's perimeter. Maintainers deploy locally; users discover and invoke models through the instance's API. Inference is local, with no forwarding of prompts/context to a remote service. Local operators supply the service and platform facilities.

### 2. Standalone disconnected inference

The local service works without public internet or continuous central-service access. Installation, updates, model lifecycle, identity, and operation use local services and transferred model packages, configuration, weights, and runtime images.

Air-gapped sites have no external network connection; air-gated sites allow controlled connectivity. External transfer procedures may differ. Required platform services must be available locally or through suitable offline equivalents.

### 3. Federated inference access

A local instance presents permitted local and remote offerings in one catalog/API and forwards remote inference to the selected instance. Remote maintainers/operators retain deployment, update, capacity, and access control. Local roles gain no remote administrative authority.

Remote requests send prompts/context beyond the local perimeter. Discovery and access policies must make that boundary explicit. CAP-01/07/08/10 define naming, authorization, availability, and accounting integration and remaining decisions.

### 4. Distributing models to independently operated sites

Maintainers distribute complete setups under model-owner conditions. External integration imports verified releases; receiving maintainers deploy and manage them under local policies, including when disconnected. They can repeat deployments without public downloads or distributor control.

Artifacts move between sites; inference executes at the receiver, where prompts/context remain. Receiving-site operation follows scenario 1 or 2. CAP-05/CAP-06 define package, compatibility, verification, and update details.

### Cross-cutting security variants

Protected models and restricted-data inference may require variants of any scenario. CAP-09/15/16 define isolation, perimeter, and confidential-processing needs. Their guarantees depend on the agreed provider/platform profile.

## High-level capabilities

This index summarizes intended outcomes. Linked definitions contain requirements, responsibilities, source evidence, and open decisions. They are not implementation designs or release commitments. Security, reliability, performance, and operability apply across capabilities; provider/platform dependencies do not remove those responsibilities. "Service operator" means the Thalamus service operator.

Background: [project features](../../README.md#features), [inference API](../../website/concepts/architecture.md#inference-api), [serving stack](../../website/concepts/architecture.md#kubernetes-ai-runtime), [operations](../../website/concepts/architecture.md#operations), and [hardware intentions](../../website/concepts/architecture.md#multi-vendor-hardware). Documentation intentions do not prove implementation maturity.

Requirement status is separate from implementation maturity:

- **Confirmed need:** The product discussion has accepted the high-level need. Wording and details remain subject to review.
- **Documented intention:** Project documentation describes the intention, but it has not yet been accepted as a product requirement.
- **Open question:** A candidate need or responsibility requires an explicit product decision.

### CAP-01: Model discovery

Inference users can discover and choose available models through their Thalamus instance without knowing deployment details. In federated deployments, discovery presents local and remote models together and identifies where each executes and which data boundary applies.

**Status:** Confirmed need. **Scenarios:** 1-3. **Definition and decisions:** [CAP-01](CAP01_model_discovery.md).

### CAP-02: Consistent inference access

Inference users can invoke available models through a common OpenAI-compatible or Anthropic-compatible interface, with supported generation, embedding, reranking, tokenization, and detokenization operations. They do not need a separate endpoint for every deployment or provider. Streamed generation responses let applications present results as they are generated; each offering's supported formats and interactions remain explicit.

**Status:** Confirmed need, including streaming and the defined operations. **Scenarios:** 1-3. **Definition and decisions:** [CAP-02](CAP02_consistent_inference_access.md).

### CAP-03: Model lifecycle management

Maintainers declare, configure, activate/deactivate, remove, and inspect deployments through common management. Deactivation withdraws discovery but retains configuration. Model replacement requires a new deployment; deprecation/end dates are informational. Planned changes follow CAP-17.

**Status:** Confirmed need. **Scenarios:** 1-4, with local deployment authority. **Definition and decisions:** [CAP-03](CAP03_model_lifecycle_management.md).

### CAP-04: Maintainer-controlled model and deployment tuning

Maintainers deploy compatible externally fine-tuned weights and adjust provider-supported parameters within site policies. Thalamus does not train or fine-tune models.

**Status:** Confirmed need. **Scenarios:** 1-4. **Definition and decisions:** [CAP-04](CAP04_maintainer_controlled_model_and_deployment_tuning.md).

### CAP-05: Controlled artifact sourcing

Deployments consume identifiable weights, images, and files from controlled OCI storage, directly or through local integration, without required public downloads. Integrity and trusted-signature verification are mandatory.

**Status:** Confirmed need, including integrity/signature verification. **Scenarios:** 1, 2, 4; remote sourcing in scenario 3 belongs to the remote site. **Definition and decisions:** [CAP-05](CAP05_controlled_artifact_sourcing.md).

### CAP-06: Model packaging and distribution

ModelPack setups, including configuration and required draft models, travel in signed OCM releases with SBOMs and all model-specific dependencies. External integration verifies/imports releases; Thalamus extracts them for local deployment. Receiving sites retain control and may apply inspectable overrides without changing signed contents.

**Status:** Confirmed need, including formats, signed releases/SBOMs, complete delivery, and local overrides. **Scenarios:** 2, 4, and staging-to-production promotion. **Definition and decisions:** [CAP-06](CAP06_model_packaging_and_distribution.md).

### CAP-07: Federated inference access

Operators connect independent remote instances; maintainers select remote offerings for the local catalog/API within site policies. Users need no separate endpoints. Remote roles retain deployment/operation authority.

**Status:** Confirmed need. **Scenario:** 3. **Definition and decisions:** [CAP-07](CAP07_federated_inference_access.md). Remote API-key authentication still requires reconciliation with CAP-08.

### CAP-08: Identity and access-policy integration

REST discovery/inference uses one configured JWT/JWS or Keystone identity integration per instance. Unauthenticated or unverifiable/unauthorized consumption is denied; local/remote checks remain independent. Kubernetes administration and CAP-10's internal integration are separately authorized.

**Status:** Confirmed need for REST identity integration and separate administration. **Scenarios:** 1-4. **Definition and decisions:** [CAP-08](CAP08_identity_and_access_policy_integration.md).

### CAP-09: Tenant isolation and sharing policies

Shared runtimes must prevent cross-request exposure of inputs, responses, and caches. Providers supply runtime protections; platforms supply infrastructure isolation. Operators publish informational labels, not admission controls or certifications. Dedicated setups are options, not fixed service classes.

**Status:** Confirmed need for shared-serving isolation and informational labels. **Scenarios:** 1-3 and receiving-site serving in 4. **Definition and decisions:** [CAP-09](CAP09_tenant_isolation_and_sharing_policies.md).

### CAP-10: Consumption limits and usage visibility

Thalamus enforces cached site, tenant, and user token budgets, request-rate limits, and concurrency limits; small token-budget overruns are possible. Users inspect usage and set personal quotas that cannot relax operator limits in their organization's system. Thalamus persists per-request raw token counts and Thalamus Consumption Units (TCU), calculated using deployment factors, with protected internal REST accounting/quota integration. Persistence failure stops inference; external reporting failure does not. Infrastructure quotas, currency conversion, billing, and chargeback remain separate.

**Status:** Confirmed need, including personal quotas, durable token/TCU accounting, and central integration. **Scenarios:** 1-3. **Definition and decisions:** [CAP-10](CAP10_consumption_limits_and_usage_visibility.md).

### CAP-11: Capacity management and efficient serving

Within supported provider configurations, model maintainers select manual scaling or autoscaling with minimum/maximum replica bounds. Operator allocations and platform capacity still apply. Configurable idle scale-to-zero keeps offerings discoverable and resumes on authorized demand; deliberate deactivation prevents resumption. The service uses ready replicas and exposes capacity pressure.

**Status:** Confirmed need; provider coverage varies. **Scenarios:** 1, 2; each site controls local capacity in 3/4. **Definition and decisions:** [CAP-11](CAP11_capacity_management_and_efficient_serving.md). Latency, throughput, warm-up, and overload behavior remain TBD.

### CAP-12: Monitoring and troubleshooting

Thalamus emits Prometheus-compatible metrics, mandatory minimal request/operator logs, and optional tracing with OpenTelemetry where supported. Signals cover lifecycle, inference, usage, capacity, federation, and accounting failures. Confidential content is excluded at every verbosity; errors respect caller permissions. Platforms operate observability; its outages alone do not stop inference.

**Status:** Confirmed need at the integration level. **Scenarios:** 1-4. **Definition and decisions:** [CAP-12](CAP12_monitoring_and_troubleshooting.md).

### CAP-13: Installation, updates, and disconnected operation

> This cross-cutting section remains in the main specification; no dedicated capability document will be created.

Operators must be able to install/update Thalamus and required serving components from local artifacts/services. Releases must document versions, prerequisites, artifact/dependency compatibility, and supported procedures. Neither public internet nor a continuously reachable central authority is required.

[CAP-05](CAP05_controlled_artifact_sourcing.md) covers sourcing and [CAP-06](CAP06_model_packaging_and_distribution.md) model packages. Vendor-to-site transport and general-purpose import are external, including air-gapped/air-gated transfers. Local OCI storage is a platform prerequisite; locally available releases must remain usable without the delivery service.

**Responsibilities:** Service operator installs/updates and checks prerequisites; platform operator supplies local facilities and cluster-level actions; provider maintainer supplies compatible releases/dependencies. CAP-03 governs local model lifecycle.

**Status:** Confirmed standalone/disconnected need. **Scenarios:** 1-4. **Open decisions:** Installation profiles, compatibility checks, update paths, configuration/data preservation, and failed-update recovery. Rollback and uninterrupted updates are not commitments. **Sources:** [Scenarios](#key-scenarios), [installation](../../website/getting-started.md), [deployment analysis](../../maks_explore_prime/obsidian/10%20Architecture/Deployment%20and%20operations.md), [packaging exploration](../../website/ipcei-cis-workshop-2026/ocm-packaging.md).

### CAP-14: Provider extensibility

One instance supports different providers through common management and Gateway API publication. Each enables at least one supported OpenAI-compatible or Anthropic-compatible interface. Shared packaging, lifecycle, discovery, security, and accounting remain Thalamus responsibilities; tuning and scaling may vary explicitly by provider.

**Status:** Confirmed need for extensibility and coexistence. **Scenarios:** 1-4. **Definition and decisions:** [CAP-14](CAP14_provider_extensibility.md). Candidate integrations are not delivery commitments.

### CAP-15: Data-perimeter and security-policy control

Thalamus enforces configured user/tenant execution permissions within operator/model-owner policies, without inspecting prompts or classifying data. Remote access cannot bypass local restrictions. Every service network link, including internal runtime and dependency traffic, requires authenticated encrypted transport.

**Status:** Confirmed need. **Scenarios:** 1-4. **Definition and decisions:** [CAP-15](CAP15_data_perimeter_and_security_policy_control.md).

### CAP-16: Confidential-processing integration

Supported end-to-end profiles integrate confidential processing and attestation, exposing advertised scope in discovery. Required protection must be established before serving, with no unprotected fallback. Hardware enablement/labeling are external; not every deployment is confidential.

**Status:** Confirmed conditional integration and no-fallback need; attestation outcomes/guarantees remain TBD. **Scenarios:** Security variant of 1-4. **Definition:** [CAP-16](CAP16_confidential_processing_integration.md). **Decisions:** [Remaining decisions](CAP16_confidential_processing_integration.md#remaining-decisions-and-evidence).

### CAP-17: Reliability and failure behavior

Users receive understandable failures without internal inference retries or silent substitution. Operators configure timeouts/support labels; cancellation follows supported interfaces. Planned changes should let admitted requests finish where possible. Recovery must be automatic where possible and preserve selection, security, and accounting. Readiness and labels do not guarantee end-to-end reliability or an SLA.

**Status:** Confirmed failure-behavior need; detailed guarantees remain TBD. **Scenarios:** 1-4. **Definition and decisions:** [CAP-17](CAP17_reliability_and_failure_behavior.md). HA is outside current scope; automatic cross-instance failover and disaster recovery are not commitments.

### CAP-18: Native provider

Thalamus delivers, tests, and maintains the native provider and its supported stack, so operators/maintainers need no external provider. Upstream projects retain responsibility for their components.

**Status:** Confirmed need. **Scenarios:** 1-4. **Definition:** [CAP-18](CAP18_native_provider.md). Specific model coverage, compatibility guarantees, and maintenance commitments are deferred.

### CAP-19: Hardware choice

Platforms supply hardware; operators expose supported configurations; maintainers select allocated resources; provider maintainers validate/document combinations. Multi-vendor choice is a goal, with differing capabilities/performance.

**Status:** Documented intention. **Scenarios:** 1-4. **Definition and decisions:** [CAP-19](CAP19_hardware_choice.md). Hardware provision/driver lifecycle are external; vendor coverage and validation remain TBD.
