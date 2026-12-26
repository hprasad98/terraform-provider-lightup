// Copyright (c) 2026 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

func TestMetricDataSource_Schema(t *testing.T) {
	d := NewMetricDataSource()

	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema() returned errors: %v", resp.Diagnostics)
	}

	attrs := resp.Schema.Attributes
	if a, ok := attrs["workspace_id"]; !ok || !a.IsRequired() {
		t.Error("workspace_id must exist and be required")
	}
	if a, ok := attrs["name"]; !ok || !a.IsOptional() {
		t.Error("name must exist and be optional")
	}
	for _, name := range []string{"id", "data"} {
		if a, ok := attrs[name]; !ok || !a.IsComputed() {
			t.Errorf("%s must exist and be computed", name)
		}
	}
	for _, removed := range []string{"metric_type", "start_date", "end_date"} {
		if _, ok := attrs[removed]; ok {
			t.Errorf("%s was removed because the Lightup client cannot filter on it", removed)
		}
	}
}

func TestMetricDataSource_Metadata(t *testing.T) {
	resp := &datasource.MetadataResponse{}
	NewMetricDataSource().Metadata(context.Background(), datasource.MetadataRequest{ProviderTypeName: "lightup"}, resp)
	if resp.TypeName != "lightup_metric" {
		t.Errorf("TypeName = %q, want lightup_metric", resp.TypeName)
	}
}
