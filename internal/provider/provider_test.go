// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2025 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// testAccProtoV6ProviderFactories is used to instantiate a provider during acceptance testing.
// The factory function is called for each Terraform CLI command to create a provider
// server that the CLI can connect to and interact with.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"lightup": providerserver.NewProtocol6WithError(New("test")()),
}

func testAccPreCheck(t *testing.T) {
	// Check that required environment variables are set for acceptance tests
	if v := os.Getenv("LIGHTUP_REFRESH_TOKEN"); v == "" {
		t.Fatal("LIGHTUP_REFRESH_TOKEN must be set for acceptance tests")
	}
}

func TestLightUpProvider_Schema(t *testing.T) {
	p := New("dev")()
	resp := &provider.SchemaResponse{}
	p.Schema(context.Background(), provider.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema() returned errors: %v", resp.Diagnostics)
	}

	// Verify required attributes exist
	if resp.Schema.Attributes["refresh_token"] == nil {
		t.Error("refresh_token attribute not found in schema")
	}
}

func TestLightUpProvider_Metadata(t *testing.T) {
	p := New("test-version")()
	resp := &provider.MetadataResponse{}
	p.Metadata(context.Background(), provider.MetadataRequest{}, resp)

	if resp.TypeName != "lightup" {
		t.Errorf("Expected TypeName 'lightup', got %s", resp.TypeName)
	}
	if resp.Version != "test-version" {
		t.Errorf("Expected Version 'test-version', got %s", resp.Version)
	}
}

func TestLightUpProvider_impl(t *testing.T) {
	var _ provider.Provider = &LightUpProvider{}
}
