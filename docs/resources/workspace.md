---
page_title: "nextdigi_workspace Resource"
description: "Manage workspace configuration under a NextDigi Infrastructure project."
---

# nextdigi_workspace

Configure a workspace without launching infrastructure. Connection IDs must belong to the same organization. Existing variables, state configuration and runner selections are preserved during updates. Archival does not destroy deployed infrastructure. Resolve active runs and retained state before archival.

## Example

```terraform
variable "project_id" {
  type = string
}

resource "nextdigi_workspace" "dev" {
  project_id        = var.project_id
  name              = "Development"
  environment       = "dev"
  repository        = "owner/repository"
  branch            = "main"
  working_directory = "terraform"
}
```

## Schema

- `project_id` (String, required) Parent project UUID. Changing this replaces the workspace.
- `name` (String, required) Workspace name.
- `environment` (String, optional) Defaults to `dev`.
- `engine` (String, optional) Defaults to `terraform`. Also supports `opentofu`.
- `engine_version` (String, optional) Defaults to `1.9.8`. Select `1.8.3` with OpenTofu.
- `repository` (String, optional) Repository path.
- `branch` (String, optional) Defaults to `main`.
- `working_directory` (String, optional) Relative directory. Defaults to `.`.
- `github_connection_id` (String, optional) Existing GitHub, GitLab or Azure DevOps source connection.
- `cloud_provider` (String, optional) Defaults to `azure`. Also supports `aws`.
- `azure_connection_id` (String, optional) Azure connection for Azure Blob state, including AWS execution.
- `aws_connection_id` (String, optional) AWS connection for AWS execution.
- `id` (String, read-only) Workspace UUID.

## Import

```shell
terraform import nextdigi_workspace.dev WORKSPACE_UUID
```
