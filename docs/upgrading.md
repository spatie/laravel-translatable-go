---
title: Upgrading
weight: 3
---

### From PHP or Rust

Keep your locale-indexed JSON schema. Replace traits and attributes with the `Model` interface. Replace property interception with an explicit `For(model, config)` view. Save with Laravel Go's native model API. There is no service-provider discovery, PHP facade, package-tools dependency or package-owned model.

Locale lists, bulk write order and fallback-any use lexical order instead of insertion order. Empty scope inputs match no rows. Empty nested maps clear only their nested path. Callback errors preserve the fallback, while mutator, storage and event errors propagate.

### Go release policy

The first release is `v0.1.0`. All later releases advance only the patch version, even when a breaking change is deliberate. Read the changelog before upgrading. The website's `v1` alias describes the documentation branch, not the module's release series.
