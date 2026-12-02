---
title: Validating translations
weight: 6
---

Validate translated attributes in your application before saving or updating the database. Laravel Go's validation rules can validate your input structs. For uniqueness, query the relevant locale's JSON value and exclude the current model ID on update.

The PHP `laravel-unique-translation` extension does not run in Go. Use native queries and enforce database constraints where possible so concurrent writes cannot bypass uniqueness checks. Mutators may return an error to reject a value before storage.
