## 0.1.0 (Unreleased)

FEATURES:

* Resources: `lightup_workspace`, `lightup_datasource`, `lightup_schema`, `lightup_table`, `lightup_metric`
* Data sources: `lightup_workspace`, `lightup_datasources`, `lightup_schema`, `lightup_table`, `lightup_metric`
* Authentication with a refresh token, using `base_url` or `cluster_id`
* Uses `github.com/hprasad98/lightup-go` v0.3.0 as a normal Go dependency

BREAKING CHANGES (before the first release):

* `lightup_metric` resource: `source_id`, `schema_name` and `table_name` are now required. Import IDs have the form `workspace_id/metric_id`.
* `lightup_metric` data source: `metric_type`, `start_date` and `end_date` are removed. Use the optional `name` instead.
* `lightup_schema` and `lightup_table`: import IDs have the form `workspace_id/source_id/schema_uuid` and `workspace_id/source_id/table_uuid`. Changing the workspace, source, schema or table name now replaces the resource.
* `lightup_table`: `query_scope`, `collection_mode` and `timestamp_column` now show the values in Lightup when they are not set. A `timeRange` scope needs `timestamp_column`.

BUG FIXES:

* `lightup_metric`: update and destroy now change the metric in Lightup. Before, they only changed the Terraform state.
* `lightup_metric`: refresh reads the metric from Lightup, so changes and deletions made elsewhere show up in the plan.
* `lightup_metric`: leaving out `is_live` creates a live metric, as documented.
* `lightup_metric`: `auto_disable_table` no longer disables a table that other metrics still use, and table lookup respects `schema_name`.
* `lightup_metric`: request and response bodies are no longer printed.
* `lightup_schema` and `lightup_table`: refresh reads them from Lightup, so profiling turned on or off elsewhere shows up in the plan. One removed from Lightup is planned for creation again, and destroying it no longer fails.
