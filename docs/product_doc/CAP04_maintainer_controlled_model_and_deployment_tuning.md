# CAP-04: Maintainer-controlled model and deployment tuning

> **Status:** Draft for review. The need is confirmed; detailed tuning support remains TBD. Compatibility with every model, runtime, or hardware configuration is not assumed.

## Purpose and scope

Maintainers deploy compatible externally fine-tuned weights and adjust provider-supported settings for hardware, model, and service requirements. Scenarios 1-4 retain local authority and model-owner/operator conditions. Thalamus performs no training or fine-tuning.

## Responsibilities

- Model maintainer: Selects compatible model weights and adjusts deployment configuration.
- Service operator: Sets permitted configurations and capacity limits.
- Provider maintainer: Documents supported options, compatibility, and limitations.

## Product requirements

- Maintainers must be able to deploy externally fine-tuned weights through the same management interface as other compatible model weights.
- Maintainers must be able to configure runtime images, parameters, environment, resource requirements, workload placement, and storage within provider and platform constraints.
- Supported options and restrictions must be documented. Provider-specific options are allowed. Settings and behavior need not be identical across providers.
- Invalid configuration must be rejected with an explanation or result in a diagnosable deployment failure under CAP-03 and CAP-12. Comprehensive compatibility checks before deployment are not assumed.

Runtime changes follow [CAP-03](CAP03_model_lifecycle_management.md); weight replacement requires a new deployment. CAP-05/06 cover artifacts, CAP-11 scaling, and CAP-19 hardware. Automatic tuning/performance guarantees are not promised.

## Evidence and remaining decisions

The native provider currently accepts a Hugging Face model reference and configurable serving workloads. Compatible fine-tuned weights can use the same path, but compatibility with every fine-tuned model has not been established. Thalamus has no dedicated adapter-management contract.

Separate adapter loading (such as LoRA), additional artifact forms, supported parameters, portability between providers, and the extent of compatibility validation remain TBD.

**Sources:** [Product scope boundary](thalamus_product.md#what-is-outside-the-product-boundary), [Model API analysis](../../maks_explore_prime/obsidian/10%20Architecture/Model%20API.md), [current model configuration](../../api/v1alpha1/model_types.go), and [native serving configuration](../../internal/operator/resources/native/engine.go).
