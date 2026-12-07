# CAP-09: Tenant isolation and sharing policies

> **Status:** Draft for review. Shared-serving isolation and informational labels are confirmed needs. Federated label handling remains open; deployment options are examples, not fixed service classes or implementation claims.

## Purpose and scope

Users/tenants share inference without cross-request data exposure. Operators describe sharing/isolation properties. Scenarios 1-3 and receiving-site serving in 4 use local policies; Thalamus neither provisions dedicated clusters nor certifies deployments. Authentication alone does not establish isolation.

## Responsibilities

| Role | Responsibility |
|---|---|
| Service operator | Defines sharing policies and operational visibility, configures access restrictions, and assigns offering labels. |
| Model maintainer | Configures model deployments within operator policies and model-owner requirements. |
| Platform operator | Supplies infrastructure isolation and operates any dedicated infrastructure. |
| Provider maintainer | Supplies and documents serving-runtime isolation capabilities and limitations. |
| Model owner | Specifies model-protection and permitted-sharing requirements. |

## Product requirements

### Shared serving

Models may serve multiple users or tenants. The runtime must prevent cross-request exposure of prompts, context, responses, and cached data, including through shared resources or runtime state.

The selected provider and runtime supply request-data isolation; the platform supplies infrastructure isolation. Supported protections and limitations must be explicit. Application-level prompt construction and guardrails remain outside this capability.

Shared workloads may affect performance; dedicated capacity/identical latency are not guaranteed. CAP-10 per-user quotas apply alongside other limits, CAP-11 governs capacity, and CAP-08/CAP-12 govern operational visibility.

### Deployment options

Organizations may choose shared serving, tenant-dedicated models on a dedicated hardware cluster, or a dedicated Thalamus instance accessible only to that tenant. The choice depends on confidentiality needs; these options do not prescribe a topology or fixed isolation classes.

Tenant-restricted consumption uses [CAP-08](CAP08_identity_and_access_policy_integration.md); administrative access remains governed by Kubernetes roles. Dedicated infrastructure does not by itself protect data from its operators. Future confidential-computing integration belongs to CAP-16 and depends on supported hardware, providers, and platform facilities.

### Informational labels

Operators must be able to label offerings with their sharing and isolation properties. Permitted users must be able to inspect the labels through [CAP-01 discovery](CAP01_model_discovery.md), including at disconnected sites.

Operators may add labels such as `VS-NfD` when the setup has the applicable certification or approval. Thalamus does not grant certification. A label alone establishes neither an isolation guarantee nor permission to submit classified data.

Labels do not grant access, select deployments, or enforce isolation-based admission. CAP-08 and CAP-15 separately govern access and data-perimeter restrictions.

For [CAP-07 federation](CAP07_federated_inference_access.md), the product owner and stakeholders must decide how to verify remote labels and whether federation operators can assign or override labels that do not apply locally. This remains TBD. A remote label must not imply that its protections cover the entire federated request path.

## Remaining decisions

- The product owner and stakeholders must decide federated label verification, local overrides, label authority, and how to distinguish remote assertions from locally accepted information.
- Label vocabulary and certification scope/evidence handling; representation belongs to the later catalog contract.
- Detailed provider isolation guarantees and validation criteria, including cache behavior and permitted operational visibility. No specific service classes or confidential-computing guarantees are assumed.
