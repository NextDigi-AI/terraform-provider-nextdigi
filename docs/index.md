---
page_title: "NextDigi Provider"
description: "Manage NextDigi Infrastructure projects and workspaces with Terraform."
---

# NextDigi Provider

Use the NextDigi provider to manage project and workspace configuration. The provider does not run Terraform inside those workspaces. NextDigi retains its separate plan, approval, state and execution workflow.

## Authentication

Sign in to NextDigi as an organization administrator. In **Developer access**, issue a time-limited configuration token for the target organization. Use read access for inspection or write access for changes. Set `NEXTDIGI_API_TOKEN` in your secret manager or environment. Revoke it when no longer needed.

## Example

```terraform
terraform {
  required_providers {
    nextdigi = {
      source  = "nextdigi-ai/nextdigi"
      version = "0.1.0"
    }
  }
}

provider "nextdigi" {}

variable "organization_id" {
  type = string
}

resource "nextdigi_project" "service" {
  organization_id = var.organization_id
  name            = "Customer portal"
}

resource "nextdigi_workspace" "dev" {
  project_id = nextdigi_project.service.id
  name       = "Development"
}
```

## Schema

- `endpoint` (String, optional) HTTPS origin. Defaults to `NEXTDIGI_ENDPOINT` or `https://app.nextdigi.ai`. Only loopback development servers may use HTTP.
- `token` (String, optional, sensitive) Configuration token. Prefer `NEXTDIGI_API_TOKEN`. Never commit tokens to configuration files.

Use the same provider source address when reusing Terraform state. Review archive and replacement plans carefully.
