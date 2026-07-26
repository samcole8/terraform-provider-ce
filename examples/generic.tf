/*
Example showing how ICE can model dependencies involving both Terraform-
managed and external resources.

`system_a` represents a Terraform resource, and one of its capabilities
(`cap_b`) is derived from the resource's `enabled` configuration.

`system_b` represents an external system, and defines a contract between
itself and `system_a`, allowing ICE to validate a dependency that Terraform
cannot otherwise enforce.
*/

terraform {
  required_providers {
    ice = {
      source = "registry.terraform.io/samcole8/ice"
    }
  }
}

provider "ice" {
  endpoint = "http://localhost:8080"
}

// Terraform-managed resource placeholder
resource "null_resource" "system_a" {
  triggers = {
    enabled       = true
    root_password = "password"
    host          = "192.168.1.10"
  }
}

// ICE configuration describing system dependencies
resource "ice_config" "main" {
  system {
    name     = "system_a"
    host     = null_resource.system_a.triggers.host
    username = "root"
    password = null_resource.system_a.triggers.root_password


    capability {
      name    = "cap_a"
      handler = "system_a"
      cmd     = "test 1 -eq 1" // or use file() to load a script; exit 0 = true, 1 = false, >1 = error
    }
    capability {
      name  = "cap_b"
      state = null_resource.system_a.triggers.enabled == "true"
    }

    capability {
      name  = "cap_c"
      state = true
    }
  }

  system {
    name = "system_b"

    requirement {
      name     = "req_a"
      contract = "((cap_a or cap_b) and cap_c)"
    }

    requirement {
      name     = "req_a"
      contract = "cap_b"
    }
  }
}
