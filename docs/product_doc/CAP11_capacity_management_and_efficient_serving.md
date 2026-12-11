# CAP-11: Capacity management and efficient serving

> **Status:** Draft for review. Manual scaling, bounded autoscaling, configurable idle scale-to-zero, and demand-triggered resumption are confirmed needs. Latency, throughput, warm-up, and overload behavior remain TBD.

## Purpose and scope

Model maintainers adjust serving capacity to demand within operator allocations and platform capacity. Thalamus uses available replicas effectively and exposes capacity pressure so operators need not rely on failed requests to detect it.

This capability applies to scenarios 1 and 2. Each site controls its own serving capacity in scenarios 3 and 4. Federation grants no authority to scale remote deployments. Disconnected sites must not depend on a continuously reachable central scaling service.

Provider coverage follows CAP-14. Requirements for a scaling mode apply to configurations that support it; unsupported selections must fail explicitly.

## Responsibilities

- Model maintainer: Selects scaling mode, replica counts and bounds, and idle policy within service limits.
- Service operator: Coordinates service-wide allocations and limits and requests additional infrastructure when needed.
- Platform operator: Supplies compute and infrastructure capacity.
- Provider maintainer: Supports and documents scaling, replica selection, and scheduling behavior and limitations.

## Product requirements

- Thalamus must offer manual/automatic modes for supported configurations, with explicit provider coverage under [CAP-14](CAP14_provider_extensibility.md). Unsupported policies cannot be silently ignored. Manual mode maintains a fixed count; automatic mode follows bounds. Manual count changes apply only in manual mode. CAP-03 deactivation overrides both and prevents resumption.
- Maintainers must be able to set minimum and maximum serving-replica counts within operator allocations. The minimum applies during non-idle operation. Separately enabled idle scale-to-zero may reduce capacity below it. Autoscaling does not allocate new infrastructure or bypass platform quotas.
- Maintainers must be able to set zero serving replicas manually and enable automatic scale-to-zero after a configurable period without inference use. Idle zero retains deployment configuration and releases serving capacity. How inactivity is defined and measured remains TBD.
- An automatically scaled-to-zero offering remains discoverable with explicit idle status and must not appear ready. An authorized inference request must trigger automatic resumption within scaling bounds and access/accounting controls. Handling of the request during startup remains TBD. Resumption does not permit internal inference retries or model substitution.
- Requests must go to eligible, ready replicas using supported provider scheduling and load information. Replica selection must not silently select a different model or instance. Optimal utilization and numeric performance guarantees are not specified.
- Through CAP-12, authorized maintainers and operators must be able to inspect scaling mode, configured bounds, requested and ready replica counts, idle/resuming state, scaling constraints or failures, and relevant demand/resource pressure. A configured maximum does not guarantee available capacity. Unsupported observations must be identified.

Setting replicas to zero manually deactivates the model and withdraws it from discovery under [CAP-03](CAP03_model_lifecycle_management.md). Automatic idle zero keeps it published under [CAP-01](CAP01_model_discovery.md). CAP-10 separately governs inference consumption limits. Planned scale-down should let admitted requests finish where possible under [CAP-17](CAP17_reliability_and_failure_behavior.md).

## Current evidence and remaining decisions

Current evidence establishes manual replica counts, native replica-aware routing, and zero-replica resource removal/withdrawal. Bounded autoscaling, inactivity detection, idle publication, and demand-triggered resumption are not established.

Autoscaling signals and rules, inactivity measurement, mode/bound changes, startup request handling, and scaling when capacity or signals are unavailable remain TBD. Latency, throughput, warm-up, overload behavior, and the time allowed for scale-down completion are not specified.

**Sources:** [Project scaling intentions](../../README.md#features), [model configuration](../../api/v1alpha1/model_types.go), [resource lifecycle analysis](../../maks_explore_prime/obsidian/10%20Architecture/Resource%20lifecycle.md), and [capacity/serving metrics](../../website/perses-dashboards.md).
