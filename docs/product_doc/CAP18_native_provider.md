# CAP-18: Native provider

> **Status:** Draft for review. Native-provider delivery is a confirmed need. Specific model coverage, compatibility guarantees, and maintenance commitments remain undefined.

## Purpose and scope

Thalamus supplies its own provider and serving stack so operators can offer inference without obtaining an external provider. This applies to scenarios 1-4. Each site operates its own deployment.

## Responsibilities

- Thalamus team: Delivers, tests, and maintains the native-provider integration and its supported stack.
- Service operator: Installs and operates the provider.
- Model maintainer: Deploys and manages models through it.
- Platform operator: Supplies required infrastructure and platform services.

## Product requirements

- Thalamus must supply the native provider without requiring an external serving provider.
- It must integrate with the common management and inference service under [CAP-14](CAP14_provider_extensibility.md).
- CAP-13 covers installation and disconnected operation. Upstream projects remain responsible for their engines and serving components. Thalamus is responsible for integrating them into the native provider.

**Sources:** [Product provider responsibility](thalamus_product.md#relationship-to-inference-engines-and-serving-platforms), [product boundary](thalamus_product.md#what-thalamus-provides), and [provider-strategy analysis](../../maks_explore_prime/obsidian/10%20Architecture/Serving%20provider%20strategy.md).
