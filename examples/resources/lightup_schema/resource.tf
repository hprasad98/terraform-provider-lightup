# Turn on profiling for a schema. Destroying the resource turns it off again.

resource "lightup_schema" "example" {
  workspace_id = "00000000-0000-0000-0000-000000000000"
  source_id    = "00000000-0000-0000-0000-000000000001"
  schema_name  = "your_schema"
  enabled      = true
}
