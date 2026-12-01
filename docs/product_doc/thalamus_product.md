# Thalamus product specification

## Purpose

> **Status:** Draft for review. This specification proposes product responsibilities; it does not describe current implementation. Detailed integration contracts and enforcement responsibilities still need agreement.

### Why Thalamus exists

Thalamus is intended to let organizations offer and consume large language model (LLM) inference as a service within infrastructure and a security perimeter they control. Application teams can use a shared, sovereign, self-hosted inference service without assembling and operating their own model-serving stacks.

Thalamus helps organizations control model artifacts, inference deployments, and serving-workload isolation. It automates model lifecycle, request routing, and serving capacity within that perimeter.

Applications remain responsible for creating and managing prompts and context. Thalamus routes inference requests to permitted deployments and integrates with provider and platform controls that protect data during inference.

### Intended value

Inference users should have a stable, standards-compatible way to discover and invoke available models, starting with an OpenAI-compatible inference interface. Using a model should not require knowledge of its provider's deployment and routing details.

Model maintainers and Thalamus service operators should have a consistent, Kubernetes-native way to manage models and make them available as a service. They should not have to coordinate provider-specific deployment, readiness, discovery, and gateway configuration separately for every model.

Vendor neutrality is a product goal. Organizations should have meaningful choice over models, accelerator hardware, and providers, avoiding dependence on a single infrastructure or serving-technology vendor. Support covers specific combinations, and provider capabilities may differ.

Intended deployments include datacenters, sovereign clouds, and disconnected satellite sites. Keeping sensitive assets within the chosen perimeter depends on Thalamus and the surrounding platform. Thalamus alone cannot establish regulatory compliance, air-gap readiness, or confidential-computing guarantees.

### Relationship to inference engines and serving platforms

Thalamus is intended to be a provider-independent model-management and inference-service layer. It combines existing serving technologies and platform services behind a consistent interface. Execution, scheduling, and optimization remain with those technologies; Thalamus does not implement a new inference engine.

Related projects have different, partly overlapping responsibilities:

- vLLM is an inference engine and model server. It executes models and handles inference requests. Thalamus adds service-level model management and inference access around engines, leaving their execution logic unchanged.
- llm-d is a Kubernetes-native distributed inference serving stack. It focuses on efficient serving at scale, including inference-aware routing and distributed execution. Thalamus uses these capabilities to support model management and a shared inference service.
- NVIDIA Dynamo is a distributed inference framework that coordinates inference engines, routing, cache reuse, and scaling. An external provider could integrate it with Thalamus.
- KServe is a Kubernetes model-serving platform for predictive and generative AI. KAITO is a Kubernetes operator suite that automates model deployment and related AI workloads. Thalamus aims to provide a common management and inference-service interface across providers, with sovereignty and platform integration as product goals.

These technologies can complement Thalamus, though some responsibilities overlap. Thalamus includes a native provider intended for independently operated, sovereign deployments across supported hardware vendors. External providers add options; an externally maintained serving platform is not required. Sovereignty depends on the complete deployment, and choosing a provider alone cannot guarantee it.

Thalamus will support a multiple-provider architecture. The project will deliver and maintain only the native provider. Other teams, vendors, or contributors maintain external providers, and support for each must be established separately.

## Terminology

| Term | Meaning |
|---|---|
| Inference engine | Software that executes a model, such as vLLM. |
| Provider | The integration that connects a serving backend to Thalamus's model-management and inference-service contract. It includes the serving stack, based on technologies such as llm-d, Dynamo, KServe, or KAITO. |
| Native provider | The provider delivered and maintained by the Thalamus team, together with its supported serving stack. The name does not imply that Thalamus develops the upstream components. |
| External provider | An additional provider maintained by another team, vendor, or contributor. |

These terms describe components. A provider maintainer is the person or team responsible for a provider.

## Roles

Roles define responsibilities and goals. One person or team may hold several roles, and a role may be shared across teams. Detailed permissions and workflows will be specified separately.

### Inference user

An inference user discovers and invokes available models through an application, AI interface, or automated client. They need understandable model information and reliable inference access without managing serving infrastructure. Permission to use a model does not grant permission to change its deployment or deploy other models.

### Model maintainer

A model maintainer selects model artifacts, configures deployments, and manages model lifecycle and availability. They use externally fine-tuned models and adjust supported deployment parameters to meet model and service requirements, within the model owner's usage conditions and the service operator's policies and capacity limits.

Each Thalamus deployment may have its own model maintainers. In satellite and federated scenarios, the remote site's maintainer manages models deployed there. The local maintainer configures bindings that expose those models locally, within the service operator's connection and access policies. A binding does not grant authority to change remote deployments.

### Thalamus service operator

A Thalamus service operator installs, configures, updates, and operates an instance. They manage access policies, consumption limits, serving-capacity allocations, providers, and connections to remote instances. They are responsible for service health and coordinate with model maintainers and platform operators. A remote connection does not grant authority over remote deployments.

### Platform operator

A platform operator supplies and operates Kubernetes, compute, networking, identity, artifact storage, security, and observability services. They provide the capacity and platform facilities Thalamus needs, without necessarily managing individual models or inference-service policies.

### Model owner

A model owner controls the rights to a model and defines its permitted distribution and use, including requirements for protecting proprietary weights. They may authorize model maintainers to deploy or distribute it without operating the receiving infrastructure or Thalamus instance.

### Provider maintainer

A provider maintainer develops and maintains a provider, including compatibility with Thalamus and support for models, hardware, and configuration options. They document capabilities and limitations for service operators and model maintainers. The Thalamus team maintains the native provider; other teams, vendors, or contributors maintain external providers.

In federated and distributed-site scenarios, local and remote identify where a role's authority applies. Each site's model maintainers, service operator, and platform operator retain responsibility for their own deployments, service, and infrastructure.

### Role coordination

Organizations decide how to assign these roles. The specification does not prescribe an organizational structure, reporting hierarchy, or operational workflow.

Thalamus separates authority over model deployments, service configuration and policies, and underlying infrastructure. Model owners' use and distribution conditions apply to deployments, and provider maintainers are responsible for the providers used to serve them.

Permissions may need to be separated or delegated along these boundaries. Holding one role must not automatically grant another role's authority. For example, inference access does not grant model-management rights, and access to remote models does not grant control over remote deployments. Detailed permission requirements will be defined per capability.

Thalamus must expose deployment readiness, capacity limitations, access restrictions, and other relevant state so the responsible roles can act. Organizations define their own approval, capacity-request, escalation, and incident-response processes.

## Boundaries

### What Thalamus provides

Thalamus manages model lifecycle and availability, exposes model discovery and inference access, and connects providers to a common service. The project supplies the multiple-provider architecture and maintains the native provider. Other teams, vendors, or contributors maintain external providers.

Thalamus will provide a packaging format that bundles models, their weights, and deployment parameters for distribution and lifecycle management in air-gapped deployments and remote satellite scenarios.

### What the surrounding platform provides

The deployment platform supplies and operates the general-purpose infrastructure and services Thalamus needs. These responsibilities do not prescribe particular vendors or products.

| Area | Surrounding platform responsibility | Thalamus responsibility |
|---|---|---|
| Kubernetes and compute | Operate clusters, networking, compute capacity, accelerators, and drivers. | Deploy and manage inference workloads on supported infrastructure through the selected provider. |
| Identity and access | Supply identities, credentials, tenant context, and identity services. | Integrate with these services and enforce the agreed model-management and inference-access policies. |
| Observability | Operate collection, storage, visualization, and alerting services for metrics, logs, and traces. | Expose relevant model-lifecycle, inference, and service-health signals for monitoring and troubleshooting. |
| Artifact storage | Operate registries and storage services for runtime images and model weights. | Integrate with controlled artifact sources and use the configured access credentials. |
| Security infrastructure | Supply certificates, secrets, keys, and infrastructure isolation facilities. | Use these facilities according to the service's security requirements. |
| Quotas and consumption limits | Supply allocated infrastructure capacity and infrastructure-level quotas. | Apply agreed inference-specific limits, such as request rate, concurrency, or token usage, and expose consumption data. |

Infrastructure quotas limit the resources available to workloads. Inference-service quotas limit how users or tenants consume the service. Their relationship, policy ownership, accounting rules, and enforcement mechanisms need further specification. Identity and authorization responsibilities must also distinguish model management from inference access.

Thalamus remains responsible for integrating with platform-provided services. The detailed specification must define required and optional dependencies, supported interfaces, and behavior when dependencies are unavailable. Disconnected deployments must work without continuous access to centrally hosted platform services.

### What is outside the product boundary

Thalamus does not provide or operate a general-purpose Kubernetes platform, implement a new inference engine, or deliver a complete identity, observability, registry, or key-management platform. It does not maintain external providers enabled by its architecture.

Regulatory compliance, sovereign operation, and confidential processing depend on the complete deployment, including infrastructure, artifacts, policies, and operational practices. Thalamus cannot guarantee these properties independently.

Model training, including fine-tuning, and application-level AI usage are out of scope. Thalamus must enable model maintainers to deploy externally fine-tuned models and adjust deployment parameters through the selected provider. Other capabilities available in a provider are not automatically Thalamus capabilities.

Thalamus does not provide application-level prompt construction, context management, content filtering, moderation, or response guardrails. Applications or separately integrated services remain responsible for these functions.

## Key scenarios

### 1. Standalone private-cloud inference

An organization operates one Thalamus instance within its controlled deployment perimeter. Model maintainers deploy and manage models locally, inference users discover and invoke them through the instance's API, and the local service operator manages service operation. The platform operator supplies the infrastructure and services defined in the Boundaries section.

Applications and users share the inference service instead of assembling separate serving stacks. Inference executes locally; prompts and context are not forwarded to a remote inference service.

### 2. Standalone disconnected inference

An organization operates the same local inference service without depending on internet access. Installation, model deployment, updates, identity, and operational services rely on locally available dependencies and transferred artifacts, including packaged models, weights, deployment parameters, and required runtime images.

This scenario includes air-gapped sites with no network connection to external systems and air-gated sites with explicitly controlled connectivity. Artifact-transfer and update procedures may differ between them. Inference must work without public internet access, and required platform services must be available locally or through suitable offline equivalents. Continuous access to central services cannot be a dependency.

### 3. Federated inference access

A local Thalamus instance connects to a remote instance whose models are deployed and operated by a separate owner. Users discover and invoke local and remote models through the local API endpoint. The endpoint presents a combined model catalog and forwards requests for remote models to the remote instance.

The remote site's model maintainers manage its deployments. Its service operator manages updates, serving-capacity allocations, and operation, coordinating infrastructure capacity with its platform operator. Local roles gain inference access through federation, with no authority to manage remote deployments.

Remote inference sends prompts and context beyond the local deployment perimeter. Model discovery and access policies must make that boundary explicit, even when users access models through a combined API. Authorization, model-name conflicts, remote availability, and quota accounting need further specification.

### 4. Distributing models to independently operated sites

A model maintainer packages a model, its weights, and deployment parameters for distribution to another site under the model owner's distribution conditions. The receiving site's model maintainer imports the artifacts and deploys and manages the model locally through its own Thalamus instance, within that site's service policies, including when the site is disconnected.

The receiving site can repeat deployments and manage the model lifecycle without fetching artifacts from public services or surrendering operational ownership to the distributing site. Package versions, compatibility, verification, and update procedures need further specification.

This scenario transfers artifacts; federated inference forwards requests. Here, execution takes place at the receiving site, and prompts and context remain within that site's inference perimeter.

### Cross-cutting security variants

Protected partner models and restricted-data inference may require security variants of any of these scenarios. They do not define separate deployment patterns. Their isolation, confidentiality, and trust requirements must be agreed with the relevant provider and surrounding platform; a Thalamus deployment does not satisfy them automatically.

## High-level capabilities

The capabilities below describe user needs and intended outcomes. They are not implementation designs or release commitments. Security, reliability, performance, and operability remain part of each capability, including when delivery depends on a provider or platform service.

Responsibilities identify high-level role ownership; detailed permissions and implementation mechanisms remain to be specified. "Service operator" means the Thalamus service operator defined in Roles. For capabilities under review, responsibility assignments are proposals and do not confirm the capability or its guarantees.

Requirement status is separate from implementation maturity:

- **Confirmed need:** The product discussion has accepted the high-level need. Wording and details remain subject to review.
- **Documented intention:** Project documentation describes the intention, but it has not yet been accepted as a product requirement.
- **Open question:** A candidate need or responsibility requires an explicit product decision.

### CAP-01: Model discovery

Inference users can discover and choose available models through their Thalamus instance without knowing deployment details. In federated deployments, discovery presents local and remote models together and identifies where each executes and which data boundary applies.

**Responsibilities:** Inference user discovers and selects models; model maintainer supplies model and deployment metadata and configures local or remote model bindings; service operator sets discovery and access policies.

**Status:** Confirmed need. **Scenarios:** 1-3. **Definition:** [CAP-01](CAP01_model_discovery.md). **Sources:** [Intended value](#intended-value), [federated inference scenario](#3-federated-inference-access), [website inference API](../../website/concepts/architecture.md#inference-api). **Open questions:** Catalog schema and required/optional fields; enrichment and client compatibility; metadata validation, authority, and overrides; prefix/alias syntax and collision checks; non-invocable model presentation; lifecycle/end-date behavior, historical retention/reactivation, freshness, and propagation guarantees.

### CAP-02: Consistent inference access

Inference users can invoke available models through a common OpenAI-compatible or Anthropic-compatible interface, with supported generation, embedding, reranking, tokenization, and detokenization operations. They do not need a separate endpoint for every deployment or provider. Streamed generation responses let applications present results as they are generated; each offering's supported formats and interactions remain explicit.

**Responsibilities:** Inference user invokes models; service operator configures and operates the inference endpoint and its access policies; provider maintainer supplies and documents the supported serving interactions.

**Status:** Confirmed need, including streaming and the defined operation families. **Scenarios:** 1-3. **Definition:** [CAP-02](CAP02_consistent_inference_access.md). **Sources:** [Intended value](#intended-value), [website inference API](../../website/concepts/architecture.md#inference-api), [project feature intentions](../../README.md#features). **Open questions:** API versions, parameter/header/event coverage, provider extensions, reranking/tokenizer contracts, client compatibility, and error mappings; in-flight/lifecycle and end-date behavior.

### CAP-03: Model lifecycle management

Model maintainers can declare model deployments, update configurations, activate or deactivate models, and remove them through a consistent management interface. They can check whether a deployment has reached its requested state and find out why a model is unavailable without managing every serving component individually.

**Responsibilities:** Model maintainer manages model deployments and investigates their state; service operator sets service policies and allocations; provider maintainer supplies lifecycle support through its provider.

**Status:** Confirmed need. **Scenarios:** 1-4, with deployment management remaining local to each site's model maintainers. **Sources:** [Product responsibilities](#what-thalamus-provides), [website native provider overview](../../website/concepts/backends/native/index.md). **Open questions:** What should happen during updates, deactivation, and removal, including to requests already in progress?

### CAP-04: Maintainer-controlled model and deployment tuning

Model maintainers can deploy externally fine-tuned models and adjust supported deployment parameters to suit their hardware, model requirements, and service objectives. Thalamus enables this configuration through the selected provider without performing model training or fine-tuning itself.

**Responsibilities:** Model maintainer selects fine-tuned artifacts and adjusts deployment parameters; service operator sets permitted configurations and capacity limits; provider maintainer documents and supports available tuning options.

**Status:** Confirmed need. **Scenarios:** 1-4. **Sources:** [Scope boundary](#what-is-outside-the-product-boundary), [provider-independent management intentions](../../website/backend-hackathon-2026/index.md). **Open questions:** Which settings are portable, which are provider-specific, and how are invalid or unsupported combinations reported?

### CAP-05: Controlled artifact sourcing

Model maintainers can deploy models using weights and runtime images from sources under the organization's control. They can identify the artifacts used by each deployment. A public model registry or internet download service must not be required.

**Responsibilities:** Model maintainer selects artifact references and configures deployment access; service operator defines permitted source and verification policies; platform operator supplies artifact storage and credential facilities; model owner defines permitted artifact use and distribution.

**Status:** Confirmed need. **Scenarios:** 1, 2, and 4; remote artifact sourcing in scenario 3 remains the remote site's responsibility under the same role division. **Sources:** [Artifact-storage boundary](#what-the-surrounding-platform-provides), [disconnected scenario](#2-standalone-disconnected-inference), [model-weight distribution motivation](../../website/ipcei-cis-workshop-2026/ocm-model-weights.md). **Open questions:** Which source types, version references, provenance information, and verification policies are required?

### CAP-06: Model packaging and distribution

Model maintainers can package models, weights, and deployment parameters for transfer so another site can reproduce the intended deployment. Receiving-site maintainers can import and manage the packages locally, including at air-gapped sites. The distributing site gains no control over the receiving site's deployment.

**Responsibilities:** Distributing model maintainer prepares packages under the model owner's distribution conditions; receiving model maintainer imports and manages deployments; each site's service operator sets transfer and import policies; platform operator supplies storage and permitted transfer facilities.

**Status:** Confirmed need. **Scenarios:** 2 and 4. **Sources:** [Packaging responsibility](#what-thalamus-provides), [distribution scenario](#4-distributing-models-to-independently-operated-sites), [artifact-distribution exploration](../../website/ipcei-cis-workshop-2026/ocm-model-weights.md). **Open questions:** What must a package contain or reference, how are runtime dependencies transferred, and how are versions, compatibility, and authenticity checked?

### CAP-07: Federated inference access

Service operators can connect to independently managed remote Thalamus instances. Within the agreed policies, local model maintainers can bind remote models into the local discovery and inference API. Users can consume those models without configuring separate endpoints. Remote roles retain authority over their deployments and operation.

**Responsibilities:** Local service operator configures remote service connections, trust, and access policies; local model maintainer configures remote-model bindings; remote model maintainer manages remote deployments; remote service operator controls remote service access and operation; platform operators supply required network connectivity.

**Status:** Confirmed need. **Scenario:** 3. **Definition:** [CAP-07](CAP07_federated_inference_access.md). **Source:** [Federated inference scenario](#3-federated-inference-access). The product discussion agreed this need; existing implementation documentation does not establish it. **Open questions:** Terminology and personal-model permissions; credential/API-key reconciliation with CAP-08; catalog, prefix, and selection-list syntax/version compatibility; renaming and selection retention/reactivation; in-flight changes and recovery details (CAP-17); federated usage/limit integration (CAP-10).

### CAP-08: Identity and access-policy integration

Service operators integrate REST discovery and inference with platform-provided identities and tenant context. Each instance uses either JWT/JWS or OpenStack Keystone; unauthenticated consumption is prohibited, and requests are denied when validation or authorization cannot be established. Local and remote authorization remain independent. Model management and service administration use separately authorized Kubernetes interfaces; consumption permissions grant no administrative rights.

**Responsibilities:** Service operator configures service identity integration and access policies; platform operator supplies identity services, credentials, and tenant context; model owner defines model-use conditions that service policies must respect.

**Status:** Confirmed need for REST identity integration and separate administrative access. **Scenarios:** 1-4. **Definition:** [CAP-08](CAP08_identity_and_access_policy_integration.md). **Sources:** [Identity boundary](#what-the-surrounding-platform-provides), [website access integration](../../website/gateway-integrations.md#authentication). **Open questions:** Identity/tenant/permission mappings; token profiles, trust scope, and compatibility; discovery/invocation and operation permissions; static keys and secure inter-organization authentication (CAP-07); validation caching, revocation, and in-flight policy; audit, disclosure, retention, and usage attribution.

### CAP-09: Tenant isolation and sharing policies

Service operators define sharing policies and publish informational sharing/isolation labels. Shared runtimes must prevent cross-request exposure of prompts, context, responses, and cached data; providers supply runtime protections and platforms supply infrastructure isolation. Dedicated setups are deployment options, not prescribed service classes. Labels do not enforce admission or establish certification, and authentication alone does not establish isolation.

**Responsibilities:** Service operator defines sharing and service-isolation policies; model maintainer configures deployments within them; platform operator supplies infrastructure isolation; provider maintainer documents and supports its provider's isolation capabilities; model owner specifies model-protection requirements.

**Status:** Confirmed need for shared-serving data isolation and informational labels. **Scenarios:** 1-3; receiving-site service operators in scenario 4 choose their own service policy within platform constraints. **Definition:** [CAP-09](CAP09_tenant_isolation_and_sharing_policies.md). **Source:** Product decisions in the linked capability definition. **Open questions:** Label vocabulary and certification scope/evidence; federated label verification, authority, and local overrides (PO/stakeholders); detailed provider/cache isolation guarantees, validation criteria, and operational visibility.

### CAP-10: Consumption limits and usage visibility

Thalamus caches and enforces site-wide, tenant, and user token budgets, request-rate limits, and concurrency limits; parallel requests may cause small token-budget overruns. Users inspect consumption and set personal quotas through the organization's primary system; personal quotas cannot relax operator limits, and blocked requests receive a clear indication. Infrastructure quotas remain separate.

Thalamus persists per-request raw token counts and Thalamus Consumption Units (TCU), calculated using model-deployment factors, and exposes both through an internal REST interface for the customer-managed integration. That external integration exports usage and supplies central quotas. Accounting-persistence failure stops inference; external reporting failure does not. Currency conversion, billing, and chargeback remain external.

**Responsibilities:** Service operator configures operator-imposed limits, integration access, export, and retention policies; platform operator supplies infrastructure allocations, infrastructure quotas, and storage facilities; model maintainer supplies deployment TCU factors; inference user manages personal quotas through the organization's primary system without changing operator limits or other users' quotas.

**Status:** Confirmed need, including personal quotas, durable token/TCU accounting, and central-system integration. **Scenarios:** 1-3. **Definition:** [CAP-10](CAP10_consumption_limits_and_usage_visibility.md). **Sources:** [Quota boundary](#what-the-surrounding-platform-provides), [website rate limiting](../../website/gateway-integrations.md#rate-limiting) and [token counting](../../website/gateway-integrations.md#token-counting). **Open questions:** Central quota synchronization: ownership/precedence, identity mapping, access, periods, freshness/outages, and changes/resets; TCU quotas, factor validation/changes/missing factors, token types, and precision/rounding; accounting fields, retention configuration/retrieval, completeness, and overrun tolerance; federated reconciliation and persistence/in-flight recovery details.

### CAP-11: Capacity management and efficient serving

Model maintainers and service operators can adjust serving capacity to demand and service objectives within the compute allocated by the platform. The service uses available model replicas effectively. Operators and maintainers can understand capacity pressure without relying solely on failed requests to detect it.

**Responsibilities:** Model maintainer configures model-serving capacity; service operator coordinates service-wide allocations and limits and requests additional infrastructure when needed; platform operator supplies infrastructure capacity; provider maintainer supplies and documents supported scaling and scheduling behavior.

**Status:** Documented intention. **Scenarios:** 1 and 2; each site's service operator, model maintainers, and platform operator manage their respective capacity responsibilities in scenarios 3 and 4. **Sources:** [Project scaling intentions](../../README.md#features), [website serving stack](../../website/concepts/architecture.md#kubernetes-ai-runtime), [service metrics](../../website/perses-dashboards.md). **Open questions:** Are manual scaling, automatic scaling, or scale-to-zero required, and what are the expected latency, throughput, warm-up, and overload behaviors?

### CAP-12: Monitoring and troubleshooting

Service operators and model maintainers observe all components through platform services using Prometheus-compatible metrics, mandatory minimal inference-request and Kubernetes-operator logs, and optional tracing with OpenTelemetry where supported. Signals cover readiness, deployment failures, request outcomes/latency, usage/quotas, resource pressure, remote connections/catalogs, and accounting failures. Confidential content is excluded at every verbosity; REST errors identify failures within caller permissions. External observability outages do not stop inference.

**Responsibilities:** Service operator monitors service health and coordinates diagnosis; model maintainer investigates model-deployment issues; platform operator operates observability services, controls telemetry access, and diagnoses infrastructure issues; provider maintainer supplies and documents provider-specific diagnostic signals.

**Status:** Confirmed need at the integration level. **Scenarios:** 1-4. **Definition:** [CAP-12](CAP12_monitoring_and_troubleshooting.md). **Sources:** [Observability boundary](#what-the-surrounding-platform-provides), [website operations](../../website/concepts/architecture.md#operations), [dashboard purposes](../../website/perses-dashboards.md). **Open questions:** Exact signals, dimensions/timing, and provider coverage; log fields, correlation/tracing coverage, default verbosity, and per-layer configuration; error formats/disclosure; telemetry loss, buffering, retries, and recovery.

### CAP-13: Installation, updates, and disconnected operation

Service operators can install and update Thalamus and its required serving components on a supported platform, with clear versions and prerequisites. At disconnected sites, installation, model lifecycle operations, and inference use locally available artifacts and platform services. Neither internet access nor a continuously reachable central authority is required.

**Responsibilities:** Service operator manages service installation and updates and coordinates offline readiness; platform operator supplies prerequisites, platform services, and any required cluster-level installation actions; model maintainer manages model artifacts and lifecycle locally; provider maintainer supplies compatible provider releases and dependency information.

**Status:** Confirmed need for standalone and disconnected operation; update procedures require review. **Scenarios:** 1-4. **Sources:** [Standalone scenarios](#key-scenarios), [website installation guide](../../website/getting-started.md), [stack-packaging intention](../../website/ipcei-cis-workshop-2026/ocm-packaging.md). **Open questions:** Which installation profiles, compatibility checks, update paths, and recovery procedures are required, and how do air-gapped and air-gated transfers differ?

### CAP-14: Provider extensibility

Provider maintainers can develop external providers that connect supported serving stacks to Thalamus's common model-management and inference-service architecture. Service operators can choose providers for the capabilities they need or reuse existing serving stacks while keeping the common Thalamus interface.

**Responsibilities:** Provider maintainer develops, tests, maintains, and documents its provider; service operator selects and operates supported providers; model maintainer configures model deployments using their supported capabilities.

**Status:** Confirmed need for extensibility. **Scenarios:** 1-4. **Sources:** [Provider responsibility](#relationship-to-inference-engines-and-serving-platforms), [provider architecture intentions](../../website/backend-hackathon-2026/index.md). **Open questions:** What is the minimum provider contract, how is compatibility demonstrated, and which concrete requirements justify external providers?

### CAP-15: Data-perimeter and security-policy control

Service operators can set policies for artifact access, inference execution, and operational data handling that respect the organization's chosen security perimeter and model-owner requirements. Model maintainers configure deployments within those policies using the platform's security facilities. Inference users can distinguish local from remote execution. Access to a remote model must not silently override restrictions on where prompts and context may be processed.

**Responsibilities:** Model owner defines model-protection and usage conditions; service operator applies service security and execution-boundary policies; model maintainer configures deployments within those policies; platform operator supplies network, key, secret, and infrastructure security controls; inference user selects permitted services appropriate to the data being submitted.

**Status:** Confirmed need at the perimeter and responsibility level. **Scenarios:** 1-4. **Sources:** [Product purpose](#why-thalamus-exists), [security boundary](#what-the-surrounding-platform-provides), [federated data boundary](#3-federated-inference-access), [project mission](../../CHARTER.md#1-mission). **Open questions:** Which placement, egress, retention, audit, and operator-access policies must the service support, and which guarantees belong to the platform?

### CAP-16: Confidential-processing integration

Model owners and inference users with stronger confidentiality needs can use a deployment profile that protects proprietary weights and sensitive inference data within an attested processing boundary. Thalamus integrates with the provider and platform facilities required for that profile. Confidential processing is not guaranteed for every deployment.

**Responsibilities:** Model owner defines weight-protection requirements; inference user selects a service appropriate to the data's confidentiality needs; model maintainer configures the model for the selected profile; service operator enables and operates the service profile; platform operator supplies attestation, key, and confidential-infrastructure facilities; provider maintainer supports and documents the required provider capabilities.

**Status:** Documented intention. **Scenarios:** Security variant across applicable deployments. **Sources:** [Security variants](#cross-cutting-security-variants), [website confidential-computing intentions](../../website/concepts/architecture.md#confidential-computing). **Open questions:** Which threat model, hardware profiles, attestation, key-release, and verification responsibilities are required?

### CAP-17: Reliability and failure behavior

Inference users receive understandable failures without silent substitution or internal inference retries; retries belong to the user application or harness. Operators configure timeouts and informational support-level labels, not measured SLA guarantees. Cancellation follows supported REST/provider behavior. Planned changes should let admitted requests finish where possible, and recovery must be automatic where possible without weakening security or accounting controls. Deployment readiness alone does not establish end-to-end reliability.

**Responsibilities:** Service operator coordinates incident diagnosis and service recovery; model maintainer resolves model-deployment issues; platform operator restores failed infrastructure or surrounding services; provider maintainer addresses provider defects; inference user handles the service's reported failure outcomes.

**Status:** Confirmed need for the stated failure behavior; detailed guarantees remain TBD. **Scenarios:** 1-4. **Definition:** [CAP-17](CAP17_reliability_and_failure_behavior.md). **Sources:** [Dependency boundary](#what-the-surrounding-platform-provides), [documented service-performance signals](../../website/perses-dashboards.md). **Open questions:** Support-label vocabulary and deployment combinations; timeout scopes/defaults and cancellation propagation; planned/security/persistence in-flight handling and completion windows; recovery detection/criteria, policy-change timing, catalog freshness/propagation, and incomplete-usage accounting. HA remains TBD and outside current scope; automatic cross-instance failover and disaster recovery are not commitments.

### CAP-18: Ecosystem catalog integration

Service operators can publish model availability and relevant deployment metadata to external asset catalogs and operational tools. Users can then discover and inspect inference resources through the organization's existing systems. Thalamus supplies model information; application workflows and general-purpose catalog functions remain outside its scope.

**Responsibilities:** Service operator configures catalog integration and metadata access policies; model maintainer supplies model and deployment metadata; platform operator supplies any platform-managed catalog infrastructure; inference user consumes the published information within its access permissions.

**Status:** Documented intention. **Scenarios:** Connected deployments; applicability to disconnected sites requires review. **Source:** [Website catalog-integration exploration](../../website/ipcei-cis-workshop-2026/naira-integration.md). **Open questions:** Is external catalog integration a core requirement or an optional integration, and what information, synchronization behavior, and access restrictions are needed?

### CAP-19: Native provider

Thalamus delivers the native provider and its supported serving stack. Service operators can install and operate it, and model maintainers can deploy models without obtaining an external provider. The Thalamus team is responsible for the native provider's compatibility, testing, and maintenance. Underlying inference engines and other upstream components remain the responsibility of their respective projects.

**Responsibilities:** Thalamus team acts as provider maintainer for the native provider and maintains its supported serving stack; service operator installs and operates it; model maintainer deploys and manages models through it; platform operator supplies the required infrastructure.

**Status:** Confirmed need. **Scenarios:** 1-4, with each site's service operator operating its provider and model maintainers managing local models. **Sources:** [Provider responsibility](#relationship-to-inference-engines-and-serving-platforms), [product responsibilities](#what-thalamus-provides), and the explicit requirement agreed in the product discussion. **Open questions:** Which models must the native provider support, and what compatibility and maintenance guarantees apply?

### CAP-20: Hardware choice

Platform operators can supply supported accelerator hardware from multiple vendors, reducing dependence on a single supplier. Model maintainers can deploy inference workloads on configurations made available by the service operator. Supported combinations and their limitations are explicit. Performance and capabilities may differ across hardware.

**Responsibilities:** Platform operator supplies accelerator hardware and drivers; service operator makes supported serving configurations available; model maintainer selects deployment resources within the available configurations and allocations; provider maintainer validates and documents its provider's supported hardware combinations.

**Status:** Documented intention. **Scenarios:** 1-4, with hardware provisioned by each site's platform operator and deployment resources selected by its model maintainers within service allocations. **Sources:** [Vendor-neutral product purpose](#intended-value), [website multi-vendor hardware](../../website/concepts/architecture.md#multi-vendor-hardware). **Open questions:** Which hardware vendors and configurations are required, how are supported combinations validated, and which must be supported by the native provider versus external providers?
