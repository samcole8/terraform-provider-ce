---
page_title: "ice Provider"
description: |-
  Terraform provider for configuring the Infrastructure Contracts Engine (ICE).
---

# ICE Provider

terraform-provider-ice is a Terraform provider for configuring the [Infrastructure Contracts Engine](https://github.com/samcole8/infrastructure-contracts-engine) (ICE) and integrating contract-based validation with Terraform-managed resources.

> **Note:** This guide covers the Terraform frontend only; documentation for the contracts model is available in the [engine documentation](https://github.com/samcole8/infrastructure-contracts-engine).

## Example Usage

```hcl
provider "ice" {
  endpoint = "http://localhost:8080"
}
```

## Schema

### Required

- `endpoint` (String) The ICE service endpoint URL.