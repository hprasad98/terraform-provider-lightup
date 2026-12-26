# Create a Lightup metric on a table and enable the table for profiling.

resource "lightup_metric" "example" {
  name         = "Row count check"
  description  = "Checks that the table is not empty."
  workspace_id = "00000000-0000-0000-0000-000000000000"
  type         = "metric"

  # The datasource that holds the table, and the table to profile.
  source_id   = "00000000-0000-0000-0000-000000000001"
  schema_name = "your_schema"
  table_name  = "your_table_name"

  # Disable the table again when this metric is destroyed.
  auto_disable_table = false
}
