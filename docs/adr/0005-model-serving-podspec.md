---
status: accepted
---
# Thalamus Model Serving Spec

## Context and Problem Statement

Thalamus needs a user-facing specification for serving engines and endpoint pickers podspecs.
Users should be able to author plain Kubernetes podspecs without re-implemented fields, while the platform fills defaults so that minimal specs work.
Invalid specs must not silently produce broken model deployments.

This ADR evaluates the spec type, where defaults are resolved, and how podspecs are validated.

## Decision Drivers

* **D1: Minimal user-facing API**. Users author `engine`/`epp` as plain Kubernetes podspecs; minimal specs such as `epp: {container.image: ghcr.io/llm-d/llm-d-router-endpoint-picker:v0.9.0}` work with platform-provided defaults.
* **D2: Validation fidelity**. Invalid specs must not silently produce broken model deployments; errors must be reported to the user.
* **D3: Operational simplicity**. Aim for low complexity; only introduce webhooks if they provide substantial value.

## Considered Options

Three independent axes:

| axis             | options                                        |
|------------------|------------------------------------------------|
| spec type        | (1) `PodSpec` / (2) `PodTemplateSpec`          |
| mutating webhook | (3) yes / (4) no                                |
| validating webhook | (5) none / (6) custom / (7) dry-run / (8) k8s import |

## Decision Outcome

Chosen option: **PodSpec, no mutating or validating webhook** (the first combination in the Decision Matrix), prioritizing a minimal user-facing API (D1) and operational simplicity (D3).

Defaults (container name/image/pull policy) are resolved by the operator at reconcile. Semantic pod errors surface in `status.conditions` at engine instantiation rather than at apply time (D2).

### Consequences

* (D1) Good, because users author plain Kubernetes podspecs and the operator fills defaults for minimal specs.
* (D1, D3) Good, because pod metadata stays operator-owned, avoiding label-merge and selector-conflict logic.
* (D3) Good, because there is no admission machinery, availability coupling, or certificate ordering to operate.
* (D3) Neutral, because defaults may track the platform version rather than being pinned at apply time.
* (D1) Bad, because users cannot set pod labels/annotations and the stored object does not show the effective spec after defaulting.
* (D2) Bad, because semantic pod errors are reported in Model status/events after apply, not as an apply-time rejection.

## Pros and Cons of the Options

The three axes are evaluated separately below; the Decision Matrix compares combinations of defaulting and validation strategies.

### Spec type: PodSpec vs PodTemplateSpec

#### PodSpec

`spec.serving.engine` is `corev1.PodSpec`; pod metadata (labels, service account) stays operator-owned.

* (D3) Good, because the operator keeps pod labels (Service selector, `thalamus.cloud/model`) and SA; no label-merge or selector-conflict logic is needed.
* (D1) Good, because the API has a smaller surface; nothing for the user to get wrong in metadata.
* (D1) Bad, because users cannot set pod labels/annotations (e.g. service-mesh or scraping annotations).

#### PodTemplateSpec

`spec.serving.engine` is `corev1.PodTemplateSpec` incl. `metadata`.

* (D1) Good, because users have full pod control (labels/annotations).
* (D1) Good, because it has the same shape as `Deployment.spec.template`.
* (D3) Bad, because the operator must merge user labels with required ones.
* (D2, D3) Bad, because there is more surface to validate.

### Defaults via mutating webhook

#### With a mutating webhook

Defaulter fills container `name`, `image`, `imagePullPolicy` at `kubectl apply`; the stored object carries the effective spec.

* (D1) Good, because `kubectl get model -o yaml` is self-describing.
* (D1) Good, because defaults are pinned at apply time (a platform upgrade does not silently swap images of existing Models).
* (D3) Bad, because webhook down + `failurePolicy: Fail` means no Model can be applied in the namespace.
* (D3) Bad, because webhook down + `failurePolicy: Ignore` means the operator still needs a resolve step as backstop → two code paths for the same defaults.
* (D3) Bad, because it needs TLS bootstrap (self-signed on operator start) and RBAC for webhook configs.

#### Without a mutating webhook

Defaults are a pure function the operator applies at reconcile; stored object is exactly what the user wrote.

* (D3) Good, because there is no admission machinery, no availability coupling, and no cert ordering for defaulting.
* (D3) Good, because there is a single source of truth; defaults may track the platform version.
* (D1) Bad, because the stored object is not self-describing (effective spec = user input + operator defaults).
* (D2) Bad, because validation at apply time can only see what the user wrote, not the effective spec after defaulting.

### Strategy for validating webhook

#### No validating webhook

Reconcile-time validation → `status.conditions`; final authority is the apiserver when the engine/epp Deployment is created (full pod validation there, for free).

* (D2, D3) Good, because there is one code path; no half-safety with holes.
* (D3) Good, because there is nothing extra to operate.
* (D2) Bad, because `kubectl apply` succeeds; the error shows seconds later in Model status/events.

#### Custom rules only

Manually implement checks that cannot be expressed by kube-builder annotations.

* (D2) Good, because it provides apply-time feedback for Thalamus-specific business rules.
* (D2) Bad, because validation is partial: schema-level and deep pod semantics issues (invalid `imagePullPolicy` enum, ports, volumes) pass through.

#### Dry-run round-trip (untested)

Webhook POSTs a scratch pod with `dryRun=All` and converts the 422 into a denial

* (D2) Good, because it uses the cluster's actual validation (always in sync, no version coupling).
* (D3) Bad, because it requires an extra API call per admission.

#### k8s import

Call `k8svalidation.ValidatePodSpec` from `k8s.io/kubernetes`.

* (D2) Good, because it provides exact apiserver podspec semantics, maintained by Kubernetes.
* (D3) Bad, because it requires ~25 `replace` directives, all version-locked to one k8s release.
* (D2) Bad, because it validates against the compiled k8s version, not the cluster's.
* (D2) Bad, because it still excludes separate admission plugins (LimitRange, PodSecurity, ResourceQuota).
* (D3) Bad, because it is discouraged by upstream [(kubernetes/kubernetes#79384)](https://github.com/kubernetes/kubernetes/issues/79384#issuecomment-505627280).

In practice: Volcano runs exactly this for every `VcJob` task template (see Notes).

### Decision Matrix

| mutating | validating | apply-time feedback | ops cost |
|----------|------------|---------------------|----------|
| no | none | schema only; rest in status | lowest |
| yes | none | schema + visible defaults; rest in status | medium |
| no | custom | schema + domain-specific checks | medium |
| yes | custom | schema + domain-specific checks + visible defaults | medium |
| no | dry-run | cluster validation of resolved scratch Pod; defaults not stored | medium |
| yes | dry-run | cluster validation of resolved scratch Pod + visible defaults | medium |
| no | k8s import | compiled-version PodSpec semantics; excludes admission plugins | highest |
| yes | k8s import | compiled-version PodSpec semantics + visible defaults; excludes admission plugins | highest |

## Notes

### Prior Art

- **Kueue**: `PodSet.Template` is a full `corev1.PodTemplateSpec` (<https://github.com/kubernetes-sigs/kueue/blob/main/apis/kueue/v1beta2/workload_types.go#L558>); validating webhook is thin and domain-specific (<https://github.com/kubernetes-sigs/kueue/blob/main/pkg/webhooks/workload_webhook.go#L169>); k8s validation funcs are *copied*, not imported ("extracted from …", <https://github.com/kubernetes-sigs/kueue/blob/main/pkg/webhooks/workload_webhook.go#L273>); `k8s.io/kubernetes` is imported only for scheduler simulation (<https://github.com/kubernetes-sigs/kueue/blob/main/go.mod>); podspec is pre-validated because it is copied from an already-admitted Job.
- **KServe**: `LLMInferenceService` embeds `*corev1.PodSpec` in 4 places (<https://github.com/kserve/kserve/blob/main/pkg/apis/serving/v1alpha2/llm_inference_service_types.go#L187>); no `k8s.io/kubernetes` import at all; validating webhook enforces domain rules like blocked env vars (<https://github.com/kserve/kserve/blob/main/pkg/apis/serving/v1beta1/inference_service_validation.go#L318>, registered in <https://github.com/kserve/kserve/blob/main/cmd/manager/main.go>); deep pod errors surface in `status.conditions` at reconcile, not at apply.
- **KServe CRD**: `container.name` is `required` with no default — users of the podspec escape hatch must write it (<https://github.com/kserve/kserve/blob/main/config/crd/full/llmisvc/serving.kserve.io_llminferenceservices.yaml>).
- **NVIDIA Dynamo**: podspec is an *override*, not the source of truth — `DynamoComponentDeployment.spec.extraPodSpec` is `*corev1.PodSpec` inlined + a separate `mainContainer` (<https://github.com/ai-dynamo/dynamo/blob/main/deploy/operator/api/v1alpha1/common.go#L209>); a custom `MarshalJSON` works around the CRD rejecting `containers: null`. Validation follows a documented "structural validation" convention: typed validators mirror the Go API type tree and compose `field.ErrorList` via exact `field.Path` — i.e. custom rules only, k8s style (<https://github.com/ai-dynamo/dynamo/blob/main/deploy/operator/internal/webhook/validation/STRUCTURAL_VALIDATION.md>).
- **Volcano**: `VcJob.spec.tasks[].template` is a full `corev1.PodTemplateSpec` (<https://github.com/volcano-sh/volcano/blob/main/staging/src/volcano.sh/apis/pkg/apis/batch/v1alpha1/job.go#L260>); the admission webhook is the one production example of the **k8s import** option — it converts to the core internal type and calls `k8scorevalid.ValidatePodTemplate` with feature-gate-aware `PodValidationOptions` (<https://github.com/volcano-sh/volcano/blob/main/pkg/webhooks/admission/jobs/validate/admit_job.go#L329>), backed by `k8s.io/kubernetes v1.36.1` + ~30 `replace` directives (<https://github.com/volcano-sh/volcano/blob/main/go.mod>).
- **KAITO**: no podspec embedding at all — `InferenceSet`/`Workspace` are fully structured (model/hardware/replicas; the only `corev1` type referenced is `ConfigMap`, <https://github.com/kaito-project/kaito/blob/main/api/v1alpha1/inferenceset_types.go>); no `k8s.io/kubernetes` import; knative-style CRD validation webhooks per resource (<https://github.com/kaito-project/kaito/blob/main/pkg/workspace/webhooks/webhooks.go>).
- **k8s import**: `ValidatePodSpec`/`ValidatePodTemplate` live in <https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/core/validation/validation.go>; import problem discussed in <https://github.com/kubernetes/kubernetes/issues/79384>.
