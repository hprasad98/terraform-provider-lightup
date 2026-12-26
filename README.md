# Terraform Provider for Lightup

This is an **unofficial** [Terraform](https://www.terraform.io) provider for [Lightup](https://lightup.ai), a data observability platform. It is not affiliated with or endorsed by Lightup. It is built with the [Terraform Plugin Framework](https://github.com/hashicorp/terraform-plugin-framework) and talks to Lightup through [lightup-go](https://github.com/hprasad98/lightup-go).

> **Status:** early development, not yet released to the Terraform Registry. Expect breaking changes. See the [CHANGELOG](CHANGELOG.md).
>
> **Not yet tested against a live Lightup server.** The tests run against an in-memory fake of the Lightup API, built from how [lightup-go](https://github.com/hprasad98/lightup-go) calls it. Field names or responses may differ on a real server. If you try it, please [open an issue](../../issues) with what worked and what did not.

The provider allows you to manage Lightup resources such as:

- **Workspaces** - Manage Lightup workspaces
- **Data sources** - Configure and manage data source connections (Databricks only for now)
- **Metrics** - Create and manage data quality metrics
- **Schemas and tables** - Activate the schemas and tables you want profiled

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.25.8, only to build from source

## Installing the provider

The provider is not on the Terraform Registry. Each version is a [GitHub release](../../releases) with a zip for each operating system and CPU.

1. Download the zip for your system from the release, for example `terraform-provider-lightup_0.1.0_linux_amd64.zip`. Check it against the release's `SHA256SUMS` file.
1. Put the zip, still zipped, in your Terraform plugins folder:

   | System | Folder |
   |---|---|
   | Windows | `%APPDATA%\terraform.d\plugins\registry.terraform.io\hprasad98\lightup\` |
   | macOS and Linux | `~/.terraform.d/plugins/registry.terraform.io/hprasad98/lightup/` |

1. Require the provider in your configuration and run `terraform init`:

   ```terraform
   terraform {
     required_providers {
       lightup = {
         source  = "hprasad98/lightup"
         version = "~> 0.1"
       }
     }
   }
   ```

`terraform init` reports the provider as `unauthenticated`, because the releases are not signed yet.

- **Other systems:** the lock file records a checksum only for the system you ran `terraform init` on. If your team or CI uses other systems, put their zips in the same folder and run, for example, `terraform providers lock -fs-mirror=<plugins folder> -platform=linux_amd64 -platform=windows_amd64`.
- **Custom CLI configuration:** if your `.terraformrc` or `terraform.rc` has a `provider_installation` block, Terraform does not look in the plugins folder by itself. Add a `filesystem_mirror` block for that folder with `include = ["registry.terraform.io/hprasad98/lightup"]`.

## Building The Provider

To build from source instead:

1. Clone the repository
1. Enter the repository directory
1. Build the provider using the Go `install` command:

```shell
go install
```

## Dependencies

This provider uses [Go modules](https://github.com/golang/go/wiki/Modules).
Please see the Go documentation for the most up to date information about using Go modules.

To add a new dependency `github.com/author/dependency` to your Terraform provider:

```shell
go get github.com/author/dependency
go mod tidy
```

Then commit the changes to `go.mod` and `go.sum`. The Lightup API client is the public module `github.com/hprasad98/lightup-go`, pinned in `go.mod`; no submodule or access token is needed.

## Using the provider

### Authentication

The provider requires a Lightup API refresh token for authentication. You can obtain this from your Lightup account settings.

### Configuration

```hcl
terraform {
  required_providers {
    lightup = {
      source = "registry.terraform.io/hprasad98/lightup"
    }
  }
}

provider "lightup" {
  base_url      = "https://your-instance.lightup.ai"  # your Lightup instance URL
  refresh_token = var.lightup_refresh_token       # Use a variable for security
}
```

### Example Usage

```hcl
# Data source to fetch workspace information
data "lightup_workspace" "example" {
  name = "My Workspace"
}

# Data source to fetch datasources
data "lightup_datasources" "example" {
  workspace_id = data.lightup_workspace.example.uuid
  name         = "my_datasource"
}

# Data source to fetch metrics (leave out name to list all)
data "lightup_metric" "example" {
  workspace_id = data.lightup_workspace.example.uuid
  name         = "Row count check"
}

# Resource to manage workspace
resource "lightup_workspace" "example" {
  name        = "My Workspace"
  description = "Workspace managed by Terraform"
}

# Resource to manage datasource
resource "lightup_datasource" "example" {
  workspace_id = data.lightup_workspace.example.uuid
  name         = "my_databricks_source"
  tags         = ["terraform", "databricks"]

  connection_config = {
    type          = "databricks"
    workspace_url = "your-databricks-workspace-url"
    http_path     = "/sql/1.0/warehouses/your-warehouse-id"
    token         = var.databricks_token
    catalog       = "your_catalog"
  }
}

# Resource to manage metric
resource "lightup_metric" "example" {
  workspace_id = data.lightup_workspace.example.uuid
  name         = "my_test_metric"
  description  = "Test metric created via Terraform"
  type         = "metric"
  source_id    = lightup_datasource.example.id
  schema_name  = "your_schema"
  table_name   = "your_table_name"
}
```

Import an existing metric with its workspace and metric IDs:

```shell
terraform import lightup_metric.example "<workspace-id>/<metric-id>"
```

## Developing the Provider

If you wish to work on the provider, you'll first need [Go](http://www.golang.org) installed on your machine (see [Requirements](#requirements) above).

To compile the provider, run `go install`. This will build the provider and put the provider binary in the `$GOPATH/bin` directory.

To generate or update documentation, run `make generate`.

To run the tests, run `make test`. They use an in-memory fake Lightup server and need no credentials.

The acceptance tests (`make testacc`) also run tests that create real resources in Lightup. They need `LIGHTUP_REFRESH_TOKEN` and either `LIGHTUP_BASE_URL` or `LIGHTUP_CLUSTER_ID`, and may cost money to run.

```shell
make test
make testacc
```

## License

[MPL-2.0](LICENSE). Parts of this project come from HashiCorp's provider scaffolding and keep their notices. See [NOTICE](NOTICE).

## Security

See [SECURITY.md](SECURITY.md) to report a vulnerability privately.
