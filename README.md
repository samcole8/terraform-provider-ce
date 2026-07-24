# terraform-provider-ice

[![GitHub release (latest by date)](https://img.shields.io/github/v/release/samcole8/terraform-provider-ice)](https://github.com/samcole8/terraform-provider-ice)
![License](https://img.shields.io/github/license/samcole8/infrastructure-contracts-engine)

terraform-provider-ice is a Terraform provider for configuring the [Infrastructure Contracts Engine](https://github.com/samcole8/infrastructure-contracts-engine) (ICE) and integrating contract-based validation with Terraform-managed resources.

## Usage

> Note: This guide covers the Terraform frontend only; documentation for the contracts model is available in the [engine documentation](https://github.com/samcole8/infrastructure-contracts-engine).

---

### Provider

#### Example Usage

```hcl
provider "ice" {
  endpoint = "http://localhost:8080"
}
```

#### Schema

##### Required

- `endpoint` (String) The ICE service endpoint URL.

---

### `ice_config` resource

#### Example Usage

```hcl
resource "ice_config" "main" {
  system {
    name     = "system_a"
    host     = "192.168.1.10"
    username = "root"
    password = "password"

    capability {
      name = "cap_a"
      cmd  = "test 1 -eq 1"
    }
  }

  system {
    name = "system_b"
    requirement {
      contract = "cap_a"
    }
  }
}
```
#### Schema

##### Optional

- `system` (Block) Defines a system and its capabilities or requirements.


##### Nested Schema for `system`

###### Required

- `name` (String) Unique identifier for system

###### Optional

- `host` (String) The system host address.
- `username` (String) The username used for system access.
- `password` (String) Password used for system access.
- `capability` (Block) Defines a capability provided by the system.
- `requirement` (Block) Defines a requirement and `contract` for the system.

##### Nested Schema for `capability`

###### Required

- `name` (String) Unique identifier for capability

###### Optional

- `state` (Boolean) Static capability state.
- `cmd` (String) Command used to evaluate the capability.
- `handler` (String) System where the capability `cmd` will execute.

##### Nested Schema for `requirement`

###### Required

- `name` (String) Unique identifier for requirement
- `contract` (String) Boolean expression describing required capabilities.

---

### Examples

Basic usage examples can be found in `examples/`.