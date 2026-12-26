# Turn on profiling for a table. Destroying the resource turns it off again.

resource "lightup_table" "example" {
  workspace_id = "00000000-0000-0000-0000-000000000000"
  source_id    = "00000000-0000-0000-0000-000000000001"
  schema_name  = "your_schema"
  table_name   = "your_table_name"
  enabled      = true

  # Optional. Left out, the values already set in Lightup are kept.
  query_scope      = "timeRange"
  timestamp_column = "updated_at"
  collection_mode  = "scheduled"
}
