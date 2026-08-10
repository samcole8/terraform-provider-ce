---
page_title: "ice_config Resource - ice"
description: |-
  Submits system, capability, and requirement configuration to the ICE engine.
---

# ice_config (Resource)

## Example Usage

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
      name = "req_a"
      contract = "cap_a"
    }
  }
}
```

## Schema

### Optional

- `system` (Block) Defines a system and its capabilities or requirements.

### Nested Schema for `system`

#### Required

- `name` (String) Unique identifier for system.

#### Optional

- `host` (String) The system host address.
- `username` (String) The username used for system access.
- `password` (String, Sensitive) Password used for system access.
- `capability` (Block) Defines a capability provided by the system.
- `requirement` (Block) Defines a requirement and `contract` for the system.

### Nested Schema for `capability`

#### Required

- `name` (String) Unique identifier for capability.

#### Optional

- `state` (Boolean) Static capability state.
- `cmd` (String) Command used to evaluate the capability.
- `handler` (String) System where the capability `cmd` will execute.

### Nested Schema for `requirement`

#### Required

- `name` (String) Unique identifier for requirement.
- `contract` (String) Boolean expression describing required capabilities.

## Examples

Basic usage examples can be found in `examples/`.