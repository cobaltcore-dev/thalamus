# CAP-19: Hardware choice

> **Status:** Draft for review. Multi-vendor hardware choice is a documented intention. Required vendors, configurations, and validation criteria remain TBD.

## Purpose and scope

Organizations can choose supported accelerator hardware while using the same Thalamus management and inference interfaces. Support depends on the selected provider, runtime, and platform. Performance and capabilities may differ.

This capability applies to scenarios 1-4. Each site supplies and controls its own hardware.

## Responsibilities

- Platform operator: Supplies and operates hardware, drivers, and the facilities that make resources available to workloads.
- Service operator: Makes supported serving configurations available within site allocations.
- Model maintainer: Selects deployment resources within those configurations and allocations.
- Provider maintainer: Validates and documents supported hardware/runtime combinations and limitations. The Thalamus team is responsible for the native provider's combinations.

## Product requirements

- Thalamus must let maintainers select platform-provided resources supported by the chosen provider, within service policies.
- Supported combinations and limitations must be explicit. Choosing a provider does not imply support for every accelerator vendor or equivalent performance.
- Hardware provisioning and driver lifecycle are outside Thalamus. CAP-04 covers deployment tuning and CAP-11 covers capacity management.

Specific vendor coverage across native and external providers remains TBD. A hardware support matrix and performance guarantees are not defined.

**Sources:** [Vendor-neutral product purpose](thalamus_product.md#intended-value), [hardware intentions](../../website/concepts/architecture.md#multi-vendor-hardware), and [scope analysis](../../maks_explore_prime/obsidian/10%20Architecture/Scope%20and%20capability%20matrix.md).
