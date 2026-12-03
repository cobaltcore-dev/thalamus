# CAP-08: Identity and access-policy integration

> **Status:** Draft for review. JWT/JWS and Keystone authentication, separate consumption/administrative permissions, and denial when validation/authorization cannot be established are confirmed needs. Identity mappings and inter-organization credentials remain open; requirements are not implementation or release claims.

## Purpose and intended outcome

Users authenticate through the instance's configured identity system and consume permitted discovery/inference functions. [CAP-02 runtime](CAP02_consistent_inference_access.md) and standalone [CAP-07 federation](CAP07_federated_inference_access.md) use the same access requirements. Operators configure integration/policies using platform facilities; consumption grants no model, connection, or service-administration rights.

## Scope and product boundaries

Scenarios 1-4. CAP-01/CAP-02 define discovery/invocation behavior. The platform supplies identity providers, provisioning, token issuance/management, and Kubernetes authentication/roles. Thalamus creates no consumption tokens or identity provider. Static API keys and inter-organization credential options remain undecided.

## Roles and responsibilities

| Role | Responsibility in this capability |
|---|---|
| Inference user | Obtains credentials through the external identity system and uses permitted discovery and inference functions. REST access does not grant administrative rights. |
| Service operator | Configures identity integration and consumption policies, including model and tenant restrictions, through administrative interfaces. Investigates access failures using protected diagnostics. |
| Platform operator | Supplies and operates identity services, credentials, trust material, security facilities, and regional identity availability. Configures Kubernetes authentication and administrative roles. |
| Model maintainer | Manages model resources and authorized remote-model selection through Kubernetes permissions. Model-management permission does not grant consumption rights. |
| Model owner | Defines permitted model use and distribution conditions that applicable service policies must respect. |

Consumption and administrative permissions must be granted separately, even to the same person. CAP-08 defines no REST administrator role.

## Product requirements

### 1. Mandatory authentication and consistent consumption behavior

Every discovery/inference request, including all supported formats/paths and complete/streamed operations, must authenticate and be authorized. Development and disconnected deployments have no unauthenticated mode. Runtime/router behavior is consistent; provider differences or availability create no exceptions. Independent instances may use different identities/policies.

### 2. Supported identity integrations

Thalamus must support signed JWT credentials using JWS and OpenStack Keystone. Each instance configures one system at a time; unconfigured-system credentials cannot establish access.

JWT validation must check configured trust, intended service use, validity period, and required identity/permission information. Keystone validation must obtain identity, scope, and authorization information without requiring token-creation authority. Both integrations must authorize the requested function after validation; a valid token grants no unconditional model access. Issuance, renewal, and identity administration remain external.

Credential presentation, token profiles, Keystone/validation compatibility, and numbers of trusted issuers/endpoints remain TBD.

### 3. Discovery and invocation permissions

Discovery exposes only permitted offerings/metadata under [CAP-01](CAP01_model_discovery.md#5-publication-visibility-and-permissions). Visibility does not authorize invocation; whether invocation implies discovery remains TBD. Invocation must respect offering-specific permissions, regardless of valid credentials, known identifiers, or retained catalogs.

Tenant context must come from trusted identity information/mappings. Caller-supplied unverified identity, tenant, or permission claims cannot expand access. Model-owner conditions still apply; authentication proves neither license compliance nor CAP-09 isolation. Detailed permission scopes/matrix remain TBD.

### 4. Identity information and mapping

Both integrations must supply trusted identity, tenant/scope, and entitlement information. JWT claims and Keystone identity/project/domain/scope/roles are not assumed equivalent. A common model, configurable mappings, and preserved distinctions remain TBD for authorization and usage attribution.

External roles, including `admin`, grant no Thalamus REST administration or Kubernetes authority. Their use for consumption requires an explicit mapping/policy contract.

### 5. Separation from Kubernetes administration

Model lifecycle, runtime configuration, remote connection management, remote-model selection, and locally administered service policies use Kubernetes permissions. CAP-10's internal accounting/quota REST integration has separate authorization; it is not the REST consumption or Kubernetes administration interface.

Consumption credentials grant no administration access; unsupported paths must not expose engine administration/unrelated interfaces. Organizations may reuse an identity system for Kubernetes, but Kubernetes authentication, roles, and identity administration remain platform responsibilities.

### 6. Local and remote authorization

Local authentication/authorization must precede forwarding. The remote instance independently checks its own identity and permissions. Local permission cannot override remote denial; remote catalog or inference credentials grant no local user rights. CAP-01 visibility and local policies still apply.

Passthrough succeeds only if the remote integration accepts/authorizes the credentials. Federation implies no token translation, shared identity namespace, Thalamus token issuance, or remote deployment authority.

CAP-07 specifies configured API keys for remote inference, which must be reconciled with the open static-key decision here. Remote static-key acceptance and a Thalamus key-management system are not assumed. Secure inter-organization authentication remains undecided.

### 7. Failure behavior and disconnected operation

Missing, malformed, expired, untrusted, insufficient, or unverifiable credentials must deny disclosure, local admission, and forwarding. Identity/authorization outages cannot relax policies or permit unverified identities. Operators must distinguish validation from authorization failures within disclosure rules.

Standalone/disconnected sites use platform-operated regional identity services within permitted connectivity, without public internet or a continuously reachable external authority. Cached validation, revocation/permission-change delays, and admitted-stream handling remain TBD. There is no offline bypass, indefinite-validity assumption, immediate-revocation guarantee, or automatic right to continue a stream.

### 8. Credential protection and operational visibility

Platform facilities protect credentials/secrets. They must not appear in catalogs, errors, logs, traces, or usage records, or be exposed to model workloads merely by serving a request. Forwarding is allowed only to the selected, permitted remote connection under CAP-07. Identity/tenant disclosure follows access/data policies.

CAP-12 diagnostics must distinguish invalid credentials, permission denials, identity-dependency failures, and local/remote access failures without raw credentials. CAP-10 must receive trusted identity/tenant attribution; mapping, audit, and retention remain TBD with CAP-10/12/15.

## Related capabilities and remaining decisions

Open decisions:

- Common identity/permission model and JWT/Keystone mappings, retaining scope distinctions.
- Per-model/tenant/operation permissions, whether invocation implies discovery, and credential/API compatibility under [CAP-02](CAP02_consistent_inference_access.md).
- Trust/issuer configuration, Keystone token scopes/profiles, entitlement information, and validation interfaces.
- Static-key support and reconciliation with [CAP-07](CAP07_federated_inference_access.md). If accepted, provisioning, ownership, rotation/revocation, and management must be defined; more secure inter-organization options must be considered first.
- Cached validation, revocation/permission-change delays, propagation, and admitted-request handling with CAP-17.
- Authorization records, disclosure, identity retention, and usage attribution with CAP-10/12/15.

CAP-09 covers isolation; CAP-13 covers regional prerequisites. Consumption limits do not grant authorization.

**Source:** [Access integration](../../website/gateway-integrations.md#authentication).
