default: fmt lint install generate

build:
	go build -v ./...

EXAMPLE_DIR ?= provider-install-verification

terraform_plan: install
	cd examples/$(EXAMPLE_DIR) && terraform plan

terraform_apply: install
	cd examples/$(EXAMPLE_DIR) && terraform apply -auto-approve

terraform_destroy:
	cd examples/$(EXAMPLE_DIR) && terraform destroy -auto-approve

install: build
	go install -v ./...

lint:
	golangci-lint run

generate:
	cd tools && go generate ./...

fmt:
	gofmt -s -w -e .

test:
	go test -v -cover -timeout=120s -parallel=10 ./...

testacc:
	TF_ACC=1 go test -v -cover -timeout 120m ./...

# Install the git hooks (needs: pip install pre-commit, or uv tool install pre-commit).
hooks:
	pre-commit install

# Run every hook against every file.
pre-commit:
	pre-commit run --all-files

.PHONY: fmt lint test testacc build install generate hooks pre-commit
