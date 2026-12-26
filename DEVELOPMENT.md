# Development Setup

This document explains how to set up the Terraform provider for local development.

## Setup

1. Build and install the provider into `$(go env GOPATH)/bin`:

```shell
go install .
```

2. Tell Terraform to use that build. Add this `provider_installation` block to your Terraform CLI config file: `%APPDATA%\terraform.rc` on Windows, `~/.terraformrc` on Linux and macOS. If the file already has such a block, add only the `dev_overrides` part to it.

```hcl
provider_installation {
  dev_overrides {
    # Windows: "C:/Users/<you>/go/bin". Linux and macOS: "/home/<you>/go/bin".
    "registry.terraform.io/hprasad98/lightup" = "/home/<you>/go/bin"
  }
  direct {}
}
```

## Testing

After setup, test the provider:

```shell
cd examples/provider-install-verification
terraform plan
```

Skip `terraform init`: the provider is not in the registry yet, so it would fail.

You should see the warning about development overrides, which confirms the setup is working.

## Troubleshooting

- **"Could not load the schema"**: Make sure `go install` completed successfully and the binary exists in your GOPATH/bin
- **"The system cannot find the path specified"**: Check that the path in terraform.rc matches your actual GOPATH/bin directory

## Development Workflow

1. Make changes to the provider code
2. Run `go install` to rebuild and install
3. Run `terraform plan` to test your changes

The dev_overrides configuration ensures Terraform uses your local build instead of downloading from the registry.

## Git hooks

This repo uses [pre-commit](https://pre-commit.com).

```shell
pip install pre-commit   # or: uv tool install pre-commit
make hooks               # install the commit, commit-msg and pre-push hooks
make pre-commit          # run every hook on every file
```

- **On commit:** whitespace and line endings, secrets (gitleaks), `golangci-lint`, `go mod tidy`, `terraform fmt`, workflow and shell checks.
- **On pre-push:** `go test ./...`.
- **On commit message:** Conventional Commits.
- Generated files in `docs/` are skipped; refresh them with `make generate`.

Optional: list terms that must never enter the repo, one regular expression per line, in `.git/info/forbidden-terms`. That file stays on your machine and the `forbidden-terms` hook uses it.
