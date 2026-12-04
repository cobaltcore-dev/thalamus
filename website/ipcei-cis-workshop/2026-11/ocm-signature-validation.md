---
title: OCM Signature Validation
---

# OCM Signature Validation

We packaged the demo models into one signed OCM component, a "model catalog"
that references the [ModelPack artifacts](/ipcei-cis-workshop/2026-11/modelpack-oci-distribution).
One signature vouches for the whole set and is verified before any weight is
pulled. The catalog also transfers as one unit, so an air-gapped environment
receives everything in a single verified component, without the `ocm` CLI being
needed for the fetch itself.

## A model catalog as one signed component

For the demo we reused ModelPack artifacts that were already published, so the
component does not package the models itself. It references the OCI artifacts
as they are and wraps them with metadata and a signature. Building our own
packaging pipeline is planned for the future, to support a much wider range of
models:

```yaml
# yaml-language-server: $schema=https://ocm.software/0.25/schemas/bindings/go/constructor/schema-2020-12.json
components:
- name: sap.com/model-catalog
  version: 1.0.0
  provider:
    name: sap
  resources:
    - name: tiny-qwen2
      type: ociImage
      version: 2.5.0
      access:
        type: OCIImage/v1
        imageReference: ghcr.io/modelpack/trl-internal-testing-tiny-qwen2forcausallm-2.5:latest
    - name: facebook-opt-125m
      type: ociImage
      version: 1.0.0
      access:
        type: OCIImage/v1
        imageReference: ghcr.io/modelpack/facebook-opt-125m:latest
```

Each resource is an `ociImage` pointing at an upstream ModelPack artifact from GHCR.
The component descriptor bundles the resources required for two different models as a
verifiable, versioned unit with an owner and a signature.

For component creation and signing, refer to the OCM documentation for a full
walk-through of
[signing with plain RSA](https://ocm.software/docs/guides/sign/sign-with-plain-rsa/).

## Pulling a model out of the catalog

Once the signed component is pushed, resolving and extracting a model is two
steps. First, the OCM CLI is required to extract the component version in order
to pick the first model's image reference:

```bash
REF=your.registry/org-name/component-descriptors/sap.com/model-catalog:1.0.0
OUT=./model

IMAGE=$(ocm get cv "$REF" -o json \
  | jq -r '[.[].component.resources[].access.imageReference // empty] | first // empty')
echo "$IMAGE"
REPO=${IMAGE%@*}
```

Then the model artifacts are fetched with `modctl fetch`, restricted to the
same file patterns the artifact downloader uses in Thalamus:

```bash
modctl fetch --output "$OUT" \
  --patterns "*.safetensors" --patterns "*.json" \
  --patterns "*.txt" --patterns "*.model" --patterns "*.jinja" \
  "$REPO"
```

That pattern list is exactly the set of files the
[model artifact lifecycle](/ipcei-cis-workshop/2026-11/model-artifact-lifecycle)
pulls into an engine's volume, namely the weights, config, tokenizer, and
prompt template.

## Chain of trusts

An OCM component signature covers the whole content set as one unit, including
the descriptor, the resource references, and their metadata. Signing the
catalog therefore proves that this set of model references is intact and
issued by us, while the image layers themselves stay digest-addressed by the
registry. The verification step, `ocm verify` or the corresponding library
call, happens before any weight bytes are fetched.

## What's next

As with every hackathon deliverable, this is a working skeleton.

- Wire verification into the artifact download path. Today the resolution and
  fetch shown above is the manual flow. The next step is making the
  `ModelArtifact` downloader verify the component signature before it extracts
  the weights.
- Resolve the component reference programmatically. A real pipeline resolves references from the artifact spec and handles private-registry credentials.

Combined with the July OCM work on
[packaging Thalamus as an OCM component](/ipcei-cis-workshop/2026-07/ocm-packaging),
this is the next step toward native support for air-gapped environments.
