---
page_title: "nextdigi_project Resource"
description: "Manage a NextDigi Infrastructure project in an existing organization."
---

# nextdigi_project

A project groups workspaces. Archiving the project also archives child workspace records. Review child workspaces before removal. Retained state or active runs can block archival.

## Example

```terraform
variable "organization_id" {
  type = string
}

resource "nextdigi_project" "service" {
  organization_id = var.organization_id
  name            = "Customer portal"
  description     = "Customer-facing environments"
}
```

## Schema

- `organization_id` (String, required) Organization UUID. Changing this replaces the project.
- `name` (String, required) Project name.
- `description` (String, optional) Defaults to an empty string.
- `id` (String, read-only) Project UUID.

## Import

```shell
terraform import nextdigi_project.service PROJECT_UUID
```
