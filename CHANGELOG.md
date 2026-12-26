## 0.1.1 (December 27, 2026)

BUG FIXES:

* `lightup_workspace`: creating a workspace without `icon_id` no longer fails with "Provider produced inconsistent result".
* `lightup_workspace` and `lightup_datasource`: one deleted outside Terraform is planned for creation again, and destroying it no longer fails. Other read errors are still reported.

## 0.1.0 (December 26, 2026)

First release.

NOTES:

* Tested against an in-memory fake of the Lightup API only, not yet against a live Lightup server. Please open an issue with what works and what does not.
* Not published to the Terraform Registry. Install it from the GitHub release, as the README describes.
* Built on `github.com/hprasad98/lightup-go` v0.3.0.

FEATURES:

* **New resources:** `lightup_workspace`, `lightup_datasource`, `lightup_schema`, `lightup_table`, `lightup_metric`
* **New data sources:** `lightup_workspace`, `lightup_datasources`, `lightup_schema`, `lightup_table`, `lightup_metric`
* provider: authentication with a refresh token, using `base_url` or `cluster_id`
* `lightup_datasource`: Databricks sources
* `lightup_metric`: creates, reads, updates and deletes metrics in Lightup. Changes made outside Terraform show up in the plan. Import with `workspace_id/metric_id`. `auto_disable_table` turns profiling off for a table once no other metric uses it.
* `lightup_schema` and `lightup_table`: turn profiling on or off, and set how a table is profiled. Changes made outside Terraform show up in the plan. Import with `workspace_id/source_id/uuid`.
