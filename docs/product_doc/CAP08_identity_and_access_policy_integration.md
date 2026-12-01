# CAP-08: Identity and access-policy integration

> **Status:** Draft for review. REST authentication, separate consumption and administrative permissions, JWT/JWS and OpenStack Keystone support, and denial when validation or authorization cannot be established are confirmed requirements. Identity mappings and inter-organization credentials remain open. These requirements describe intended behavior, not current implementation or release commitments.

## Purpose and intended outcome

Inference users authenticate with the identity system configured for their Thalamus instance and can discover and invoke models within their permissions. Service operators configure the identity integration and consumption-access policies using platform-provided facilities.

The inference runtime described in [CAP-02](CAP02_consistent_inference_access.md) and independently operable federation/router described in [CAP-07](CAP07_federated_inference_access.md) must use the same REST consumption authentication and authorization requirements. Neither may allow unauthenticated consumption.

Model lifecycle and service administration use the Kubernetes API. REST consumption permissions grant no authority to manage models, remote connections, or Thalamus configuration.

## Scope and product boundaries

- CAP-08 defines authentication and authorization for REST model discovery and inference consumption. Discovery information and invocation behavior remain governed by CAP-01 and CAP-02.
- Thalamus must support signed JWT credentials using JWS (JWT/JWS) and OpenStack Keystone. Each instance uses one configured identity system at a time.
- Thalamus validates supplied credentials and establishes whether the caller may use the requested service function. A valid token alone does not grant discovery or invocation rights.
- The platform supplies identity providers, identity provisioning, and token issuance and management. Thalamus includes no identity provider and creates no consumption tokens.
- Kubernetes roles and permissions separately control administrative access to Thalamus custom resources (CRs) and other platform resources. Kubernetes identity-provider configuration is outside this capability.
- Static API-key support, key management, and more secure inter-organization credential options remain product decisions.

## Roles and responsibilities

| Role | Responsibility in this capability |
|---|---|
| Inference user | Obtains credentials through the external identity system and uses permitted discovery and inference functions. REST access does not grant administrative rights. |
| Service operator | Configures identity integration and consumption policies, including model and tenant restrictions, through administrative interfaces. Investigates access failures using protected diagnostics. |
| Platform operator | Supplies and operates identity services, credentials, trust material, security facilities, and regional identity availability. Configures Kubernetes authentication and administrative roles. |
| Model maintainer | Manages model resources and authorized remote-model selection through Kubernetes permissions. Model-management permission does not grant consumption rights. |
| Model owner | Defines permitted model use and distribution conditions that applicable service policies must respect. |

One person may hold both consumption and administrative permissions, but each must be granted separately. There is no REST administrator role in this capability.

## Product requirements

### 1. Mandatory authentication and consistent consumption behavior

Every REST discovery and inference request must authenticate through the receiving instance's configured identity system. Unauthenticated consumption is prohibited in standalone, development, and disconnected deployments alike.

The runtime and federation/router must follow the same CAP-08 credential-validation, consumption-permission, and access-denial contract. Model availability and provider differences must not create authentication exceptions. Independently operated instances may use different identities and policies.

Authentication must cover CAP-02's supported consumption operations and CAP-01 discovery, including complete and streamed inference requests. Alternate formats or paths must not bypass access policies.

### 2. Supported identity integrations

Operators must be able to configure either JWT/JWS or OpenStack Keystone. Callers need credentials only from the configured system; credentials from an unconfigured system must not establish access.

For JWT/JWS, Thalamus must validate the signed token against configured trust and intended service use, including its validity period and required identity and permission information. Token issuance, renewal, and identity administration remain outside Thalamus.

For Keystone, Thalamus must validate the token through its supported integration and obtain the identity, scope, and authorization information needed to decide consumption access. Validation must not require token-creation authority.

Both integrations must authorize the requested discovery or inference function after validation. External identity information must not grant unconditional access to all models.

The integration contract must define credential presentation, token profiles, Keystone compatibility, and validation interfaces. The number of trusted issuers or identity-service endpoints also remains open; choosing one identity system does not settle it.

### 3. Discovery and invocation permissions

Detailed permission scopes, policy behavior, and the permission matrix remain to be specified.

Discovery must expose only offerings and metadata permitted by the caller's policies under [CAP-01](CAP01_model_discovery.md#5-publication-visibility-and-permissions). Visibility does not authorize invocation. Whether invocation permission grants discovery visibility remains to be defined.

Invocation must respect the caller's applicable permissions for the selected offering. Authenticating successfully, knowing a model identifier, or finding a model in a retained catalog must not bypass authorization.

Access decisions must use tenant context from trusted identity information or an agreed trusted mapping. Unverified request information must not let callers claim another identity, tenant, or permission.

Service policies must respect model-owner conditions. Identity integration alone does not establish license or usage compliance. Workload isolation requires separate controls under CAP-09.

### 4. Identity information and mapping

Both integrations must provide trusted identity, tenant or scope, and consumption-entitlement information sufficient for access decisions. Their concepts must not be assumed identical.

A common identity or permission model is not yet agreed. Product work must determine whether configurable mappings should translate JWT claims and Keystone identity, project, domain, scope, or role information into shared concepts for access policies and consumption attribution, and which distinctions must remain visible.

An external role name, including `admin`, grants no Thalamus REST administrative role or Kubernetes authority. Using external roles to grant consumption permissions requires an explicit integration and policy contract.

### 5. Separation from Kubernetes administration

Model lifecycle, runtime configuration, remote connection management, remote-model selection, and service policies use the Kubernetes administrative interface. Platform-supplied Kubernetes roles and permissions separate access to CRs and operations.

Consumption credentials apply only to REST discovery and invocation. They grant no administrative access through the consumption endpoint. Unsupported paths must not expose administrative or unrelated serving-engine interfaces.

Organizations may use the same identity system for Kubernetes authentication. Kubernetes authentication, role assignment, and identity-provider administration remain platform responsibilities outside CAP-08.

### 6. Local and remote authorization

The federation/router must authenticate and authorize the caller locally before forwarding an inference request. The selected remote instance independently applies its own authentication and authorization policies. Local permission does not override a remote denial, and a remote credential does not grant local consumption rights.

Remote catalog retrieval authorized by the operator informs local publication without granting every local user discovery or invocation rights. The catalog remains subject to CAP-01 visibility rules and local CAP-08 policies.

Each participating instance uses its own configured identity system. Passthrough credentials can establish remote access only when the selected remote instance accepts and authorizes them under its integration. Federation does not imply cross-system token translation, shared identity namespaces, token issuance by Thalamus, or authority over remote deployments.

CAP-07 specifies configured API keys for remote inference, which must be reconciled with the open static-key decision here. Remote static-key acceptance and a Thalamus key-management system are not assumed. Secure inter-organization authentication remains undecided.

### 7. Failure behavior and disconnected operation

A request must be denied whenever trusted credential validation or authorization cannot be established. Missing, malformed, expired, untrusted, or insufficient credentials must not result in discovery disclosure, local inference admission, or remote inference forwarding.

Identity-service or authorization-dependency outages must not allow unauthenticated access, relaxed policies, or unverified identities. Authorized operators must be able to distinguish validation and authorization failures. Caller-facing information must follow disclosure policies.

Standalone and disconnected deployments must use regional identity services within permitted connectivity. Consumption authentication must not require public internet access or a continuously reachable authority outside that perimeter. The platform operates the regional identity system and is responsible for its availability.

Reuse of trusted validation results and acceptable revocation or permission-change delays remain open. This draft allows no offline authentication bypass and implies no indefinite validity, immediate revocation guarantee, or right to continue an already-started stream.

### 8. Credential protection and operational visibility

Credentials and identity-integration secrets must be protected using platform security facilities. Tokens and other secrets must not appear in catalogs, user-facing errors, routine logs, traces, or usage records. Disclosure of identity and tenant information must follow applicable access and data-handling policies.

Serving a request alone must not expose its consumption credentials to model workloads. Credentials may be forwarded only to the selected, permitted remote connection under the federation authentication contract.

Authorized operators must be able to distinguish invalid credentials, permission denials, identity-dependency failures, and local/remote access failures without recording raw credentials. CAP-12 defines diagnostic signals and access restrictions.

Trusted identity and tenant information needed for usage attribution must be available to the consumption controls defined in CAP-10. The identity mapping, attribution rules, audit requirements, and permitted retention of that information remain to be specified with CAP-10, CAP-12, and CAP-15.

## Observable acceptance outcomes

- An instance configured for JWT/JWS authenticates and authorizes consumption without requiring Keystone credentials; an instance configured for Keystone does so without requiring JWT credentials. An unconfigured credential system cannot establish access.
- Missing or invalid credentials cannot retrieve protected discovery information, invoke a local model, or cause remote inference forwarding. There is no unauthenticated consumption configuration.
- A caller with discovery permission but no invocation permission can inspect only permitted catalog information and cannot invoke the offering merely because it is listed.
- Model and tenant restrictions prevent a validated caller from consuming an offering outside their permitted scope. Unverified caller-supplied identity or tenant information cannot expand access.
- REST consumption permissions do not enable model lifecycle changes, remote connection management, or service administration. Kubernetes roles independently separate access to the relevant CRs and operations.
- The inference runtime and standalone federation/router enforce the same consumption-access requirements across their supported API formats and operations.
- Local denial prevents forwarding regardless of remote credential privileges. A remote denial is not overridden by local permission, and remote catalog retrieval does not confer local user entitlements.
- A disconnected site authenticates against its dedicated regional identity system without public internet dependence. When required validation or authorization cannot be established, consumption is denied.
- Operators can investigate access failures through protected diagnostics without exposing tokens or granting callers access to sensitive identity or service information.

## Related capabilities and remaining decisions

| Capability | Relationship or decision still required |
|---|---|
| [CAP-01: Model discovery](CAP01_model_discovery.md) | Discovery permissions, protected metadata, and the presentation of discovery-visible but non-invocable offerings. |
| [CAP-02: Consistent inference access](CAP02_consistent_inference_access.md) | Applies CAP-08 to all supported consumption operations; integration work must align credential presentation and permission-appropriate failures with the API contracts. |
| CAP-03: Model lifecycle management | Uses Kubernetes administrative permissions independently of REST consumption access. |
| [CAP-07: Federated inference access](CAP07_federated_inference_access.md) | Applies CAP-08 to the router's consumption interface and preserves independent local and remote decisions. Static API keys and secure inter-organization credentials require reconciliation. |
| CAP-09: Tenant isolation and sharing policies | Defines service isolation beyond authenticated identity and tenant-based access. |
| CAP-10: Consumption limits and usage visibility | Requires trusted caller and tenant attribution without treating consumption limits as authorization grants. |
| CAP-12: Monitoring and troubleshooting | Defines protected access-failure diagnostics and operational visibility. |
| CAP-13: Installation, updates, and disconnected operation | Establishes identity-integration prerequisites and regional dependency readiness. |
| CAP-15: Data-perimeter and security-policy control | Defines transport, credential handling, execution-boundary, audit, and retention requirements. |
| CAP-17: Reliability and failure behavior | Defines identity-dependency failure outcomes, revocation timing, policy-change propagation, and handling of in-flight requests and streams. |

Open product decisions:

1. Whether a common identity and permission model is needed, and how JWT and Keystone information would map to it without losing scope distinctions.
2. The detailed consumption-permission model, including per-model and tenant rules, whether invocation implies discovery, and whether different inference operations require separate permissions.
3. Supported identity-service compatibility profiles and trust configuration, including issuer scope, Keystone token scopes, and the information required to establish Thalamus consumption entitlement.
4. Whether static API keys should be supported at all. If selected, their provisioning, ownership, rotation, revocation, and management responsibilities must be specified. More secure inter-organization credential options must be considered before confirming CAP-07's API-key mode.
5. The acceptable delay for revocation and permission changes, any reuse of trusted validation results, and the treatment of already-admitted requests and streams.
6. Required authorization records, diagnostic disclosure, identity-data retention, and consumption-attribution information.
