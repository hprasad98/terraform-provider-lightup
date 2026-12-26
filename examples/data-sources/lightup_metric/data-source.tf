data "lightup_workspace" "example" {
  name = "My Workspace"
}

# Leave out name to list every metric in the workspace.
data "lightup_metric" "example" {
  workspace_id = data.lightup_workspace.example.uuid
  name         = "Row count check"
}
