# Migration to the thalamus-ai Organization and Repository Split

The current Thalamus implementation is a single operator that reconciles one `Model` CRD into a
complete vLLM and llm-d serving runtime. The repository that hosts this
implementation, formerly `cobaltcore-dev/thalamus`, has been transferred to
`thalamus-ai/provider-native`. To support an arbitrary number of runtimes
without making the central repository responsible for integrating each runtime,
the project is being split into two planes. The core repository
(`thalamus-ai/thalamus`) owns the provider-independent API and components common to every runtime. Each runtime is served by an independent provider: a standalone controller that translates core `Model`
resources into runtime-specific resources and reports status back. The majority of the existing
Thalamus implementation becomes the native runtime. The first external provider will integrate the NVIDIA Dynamo runtime.

## Repository structure

### Core: `thalamus-ai/thalamus`

The core repository is provider-independent. It owns the runtime-neutral API
and the components common to every runtime.

| Component | Description | Origin |
|---|---|---|
| `Model` CRD (`core.thalamus.cloud/v1alpha1`) | Runtime-neutral description of what to serve. References a provider. | From Hackathon. |
| `Provider` CRD (`core.thalamus.cloud/v1alpha1`) | Description of an available provider. | From Hackathon. |
| Gateway controller | Exposes every Ready `Model` under one OpenAI-compatible endpoint and maintains the `/v1/models` model list. | From `cobaltcore-dev/thalamus`. |
| Website | Runtime-neutral documentation pages and links to provider-specific documentation. | Partially from `cobaltcore-dev/thalamus`. |
| Provider conformance test harness | Validates that providers implement the core contract. | New. |
| Helm chart, CI, e2e | Packaging and verification for the core. | New. |

### Native provider: `thalamus-ai/provider-native`

The native provider owns both the translation controller and the native runtime based on vLLM and llm-d with its own `Model` representation.

| Component | Description | Origin |
|---|---|---|
| `Model` CRD (`native.thalamus.cloud/v1alpha1`) | Native model description with all current features. | From `cobaltcore-dev/thalamus`. |
| `ModelArtifact` CRD (`native.thalamus.cloud/v1alpha1`) | Description of `ModelArtifact` lifecycle and distribution. Future goal: make `ModelArtifact` runtime-neutral and move it to core. | From `cobaltcore-dev/thalamus`. |
| Core Model controller | Translates core `Model`s to native `Model`s and `ModelArtifact`s. | From Hackathon. |
| Native Model controller | Reconciles native `Model`s into engine, router, ... | From `cobaltcore-dev/thalamus`. |
| ModelArtifact controller | Reconciles artifacts and initiates download jobs. | From `cobaltcore-dev/thalamus`. |
| Website | Pages specific to the native runtime. | From `cobaltcore-dev/thalamus`. |
| Helm chart, CI, e2e, examples | Packaging and verification for the provider and runtime. | From `cobaltcore-dev/thalamus`. |

### Dynamo provider: `thalamus-ai/provider-dynamo`

The NVIDIA Dynamo provider is the first external provider.

| Component | Description | Origin |
|---|---|---|
| Core Model controller | Translates core `Model` resources into `DynamoGraphDeployment` (`nvidia.com/v1beta1`). | From Hackathon. |
| Helm chart, CI, e2e, examples | Packaging and verification for the provider. | New. |

## Website structure

Runtime-neutral content lives in the core repository. 
Native-specific content remains in the
provider-native documentation. The core website links to the documentation of all available providers in Thalamus.

### Core: `thalamus-ai/thalamus`

| Content area | Description | Origin |
|---|---|---|
| Landing page | Entry point and overview of the project. | From `cobaltcore-dev/thalamus`. |
| High-level architecture | Conceptual, non-technical overview of the system. | From `cobaltcore-dev/thalamus`. |
| Provider architecture | Write-up of the out-of-tree provider design. | New. |
| Concepts | Explanation of all concepts, such as Provider, Runtime, and Engine. | New. |
| Gateway integrations | How-to for authentication, token counting and rate limiting on the gateway. | From `cobaltcore-dev/thalamus`. |
| Integrations | Open WebUI and Perses dashboards guides. | From `cobaltcore-dev/thalamus`. |
| Getting started | Hands-on install of core CRDs, controllers, and gateway. Link to provider-specific getting started guides. Inference using core `Model`s. | From `cobaltcore-dev/thalamus`. |
| Request flow | Step-by-step walkthrough of a request through the runtime and gateway. | From `cobaltcore-dev/thalamus`. |
| API reference | Reference for `core.Model` and `Provider`. | New. |
| Community and workshops | Write-ups of the IPCEI-CIS hackathons. | From `cobaltcore-dev/thalamus`. |

Native provider documentation is linked from this website.

### Native provider: `thalamus-ai/provider-native`

| Content area | Description | Origin |
|---|---|---|
| Runtime architecture | Technical deep-dive into the native runtime. | From `cobaltcore-dev/thalamus`. |
| Getting started | Hands-on install of the `provider-native` Helm chart. Inference using native `Model`s without a gateway. | From `cobaltcore-dev/thalamus`. |
| API reference | Reference for the native `Model` and `ModelArtifact`. | From `cobaltcore-dev/thalamus`. |
| ModelArtifacts | Explanation of `ModelArtifact` and guidance on how to use it. | New. |
| Demo | Walkthrough of the current implementation in action. | From `cobaltcore-dev/thalamus`. |
| Release notes | Notes for the native provider releases. | From `cobaltcore-dev/thalamus`. |

### Dynamo provider: `thalamus-ai/provider-dynamo`

The Dynamo provider maintainers will be responsible for the implementation and content of the respective documentation website.

## Open questions

- Where does the ADR log live: in core or in the provider? Provisional working
  assumption: split the ADRs by subject.
