# Copyright (c) HashiCorp, Inc.

terraform {
  required_providers {
    lightup = {
      source = "registry.terraform.io/hprasad98/lightup"
    }
  }
}

provider "lightup" {
  base_url      = "https://your-instance.lightup.ai"
  refresh_token = var.lightup_refresh_token
}


variable "lightup_refresh_token" {
  description = "Lightup API refresh token"
  type        = string
  sensitive   = true
}

variable "databricks_token" {
  description = "Databricks API token"
  type        = string
  sensitive   = true
}

data "lightup_workspace" "example" {
  name = "My Workspace"
}


output "lightup_workspace_existing" {
  value = data.lightup_workspace.example
}

data "lightup_datasources" "example" {
  workspace_id = data.lightup_workspace.example.uuid
  name         = "example_databricks_source"
}

output "lightup_datasource_existing" {
  value = data.lightup_datasources.example
}


resource "lightup_datasource" "databricks_test_v2" {
  workspace_id = data.lightup_workspace.example.uuid
  name         = "tf_databricks_unique_test"
  tags         = ["terraform", "databricks", "sample data"]

  connection_config = {
    type          = "databricks"
    workspace_url = "your-workspace.cloud.databricks.com"
    http_path     = "/sql/1.0/warehouses/your-warehouse-id"
    token         = var.databricks_token
    catalog       = "samples"
  }
}

output "lightup_datasource_created" {
  value = {
    id   = resource.lightup_datasource.databricks_test_v2.id
    name = resource.lightup_datasource.databricks_test_v2.name
    uuid = resource.lightup_datasource.databricks_test_v2.uuid
    type = resource.lightup_datasource.databricks_test_v2.type
    tags = resource.lightup_datasource.databricks_test_v2.tags
  }
}

resource "lightup_metric" "example" {
  workspace_id = data.lightup_workspace.example.uuid
  name         = "tf_test_metric"
  description  = "Test metric created via Terraform"
  type         = "metric"
  source_id    = lightup_datasource.databricks_test_v2.id
  schema_name  = "your_schema"
  table_name   = "your_table_name"
}

output "lightup_metric_created" {
  value = {
    id           = resource.lightup_metric.example.id
    name         = resource.lightup_metric.example.name
    description  = resource.lightup_metric.example.description
    workspace_id = resource.lightup_metric.example.workspace_id
    type         = resource.lightup_metric.example.type
    active       = resource.lightup_metric.example.active
  }
}
