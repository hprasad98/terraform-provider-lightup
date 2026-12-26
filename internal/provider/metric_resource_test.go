// Copyright (c) 2026 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const metricAddress = "lightup_metric.test"

// metricConfig returns a configuration with one metric on sales.orders. extra
// holds further attributes of the metric.
func (f *fakeLightup) metricConfig(name, extra string) string {
	return fmt.Sprintf(`
provider "lightup" {
  base_url      = %q
  refresh_token = "not-a-real-token"
}

resource "lightup_metric" "test" {
  name         = %q
  workspace_id = %q
  source_id    = %q
  type         = "metric"
  schema_name  = "sales"
  table_name   = "orders"
  %s
}
`, f.url, name, testWorkspaceID, testSourceID, extra)
}

// checkMetric runs check on the metric stored on the server.
func (f *fakeLightup) checkMetric(check func(metadata, config map[string]interface{}) error) resource.TestCheckFunc {
	return func(*terraform.State) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		metric, ok := f.metrics[testMetricID]
		if !ok {
			return errors.New("metric is not on the server")
		}
		return check(mapValue(metric, "metadata"), mapValue(metric, "config"))
	}
}

func (f *fakeLightup) checkDestroyed(*terraform.State) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.metrics[testMetricID]; ok {
		return errors.New("metric is still on the server after destroy")
	}
	return nil
}

// Each step of resource.UnitTest also fails when a second plan is not empty.
func TestMetricResource_Lifecycle(t *testing.T) {
	fake := newFakeLightup(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             fake.checkDestroyed,
		Steps: []resource.TestStep{
			{
				Config: fake.metricConfig("first", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(metricAddress, "id", testMetricID),
					resource.TestCheckResourceAttr(metricAddress, "table_uuid", testTableUUID),
					resource.TestCheckResourceAttr(metricAddress, "is_live", "true"),
					resource.TestCheckResourceAttr(metricAddress, "description", ""),
					resource.TestCheckNoResourceAttr(metricAddress, "polling_window"),
					fake.checkMetric(func(metadata, config map[string]interface{}) error {
						if metadata["name"] != "first" || config["isLive"] != true || config["synchronizationDelay"] != float64(3600) {
							return fmt.Errorf("unexpected metric: %v %v", metadata, config)
						}
						if enabled, _ := fake.tableConfig["enabled"].(bool); !enabled {
							return errors.New("table was not enabled")
						}
						return nil
					}),
				),
			},
			{
				Config: fake.metricConfig("second", `
  description           = "updated"
  query_sql             = "SELECT COUNT(*) AS n FROM sales.orders"
  value_column_names    = ["n"]
  tags                  = ["b", "a"]
  is_live               = false
  synchronization_delay = 60
  polling_window        = "hour"
  collection_mode_type  = "customScheduled"
  crontab_expression    = "0 1 * * *"
  failing_records_sql   = "SELECT 1"`),
				Check: fake.checkMetric(func(metadata, config map[string]interface{}) error {
					mode, table := mapValue(config, "collectionMode"), mapValue(config, "table")
					if metadata["name"] != "second" || metadata["description"] != "updated" || config["isLive"] != false ||
						config["synchronizationDelay"] != float64(60) || config["pollingWindow"] != "hour" ||
						mode["crontabExpression"] != "0 1 * * *" || table["sql"] != "SELECT COUNT(*) AS n FROM sales.orders" ||
						!slices.Equal(valueColumnNames(config), []string{"n"}) || config["failingRecordsSql"] != "SELECT 1" {
						return fmt.Errorf("update did not reach the server: %v %v", metadata, config)
					}
					if metadata["ownedBy"] != "server" || config["serverSetting"] != "keep me" {
						return errors.New("update dropped settings the provider does not manage")
					}
					return nil
				}),
			},
			{
				ResourceName:      metricAddress,
				ImportState:       true,
				ImportStateId:     testWorkspaceID + "/" + testMetricID,
				ImportStateVerify: true,
			},
			{
				ResourceName:  metricAddress,
				ImportState:   true,
				ImportStateId: testMetricID,
				ExpectError:   regexp.MustCompile("Invalid Import ID"),
			},
			{
				// Removing the optional attributes puts the defaults back.
				Config: fake.metricConfig("second", ""),
				Check: fake.checkMetric(func(metadata, config map[string]interface{}) error {
					_, hasFailing := config["failingRecordsSql"]
					tags, ok := metadata["tags"].([]interface{})
					if metadata["description"] != "" || config["isLive"] != true || config["pollingWindow"] != "day" || hasFailing ||
						!ok || len(tags) != 0 || mapValue(config, "collectionMode")["type"] != "scheduled" {
						return fmt.Errorf("defaults were not restored: %v %v", metadata, config)
					}
					return nil
				}),
			},
		},
	})
}

func TestMetricResource_Drift(t *testing.T) {
	fake := newFakeLightup(t)
	config := fake.metricConfig("stable", `tags = ["b", "a"]`)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             fake.checkDestroyed,
		Steps: []resource.TestStep{
			{Config: config},
			{
				// The server may return tags in any order.
				PreConfig: func() {
					fake.change(func() {
						mapValue(fake.metrics[testMetricID], "metadata")["tags"] = []interface{}{"a", "b"}
					})
				},
				Config:   config,
				PlanOnly: true,
			},
			{
				// Changed outside Terraform: an optional attribute that is not configured, and the name.
				PreConfig: func() {
					fake.change(func() {
						mapValue(fake.metrics[testMetricID], "metadata")["name"] = "renamed"
						mapValue(fake.metrics[testMetricID], "config")["pollingWindow"] = "minute"
					})
				},
				Config: config,
				Check: fake.checkMetric(func(metadata, config map[string]interface{}) error {
					if metadata["name"] != "stable" || config["pollingWindow"] != "day" {
						return fmt.Errorf("drift was not corrected: %v %v", metadata["name"], config["pollingWindow"])
					}
					return nil
				}),
			},
			{
				// Deleted outside Terraform: the metric is created again.
				PreConfig: func() { fake.change(func() { delete(fake.metrics, testMetricID) }) },
				Config:    config,
				Check:     resource.TestCheckResourceAttr(metricAddress, "id", testMetricID),
			},
		},
	})
}

func TestMetricResource_DeleteFailureIsReported(t *testing.T) {
	fake := newFakeLightup(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             fake.checkDestroyed,
		Steps: []resource.TestStep{
			{Config: fake.metricConfig("kept", "")},
			{
				PreConfig:   func() { fake.change(func() { fake.rejectDelete = true }) },
				Config:      fake.metricConfig("kept", ""),
				Destroy:     true,
				ExpectError: regexp.MustCompile("metric has monitors"),
			},
			{
				PreConfig: func() { fake.change(func() { fake.rejectDelete = false }) },
				Config:    fake.metricConfig("kept", ""),
			},
		},
	})
}

func TestMetricResource_AutoDisableTable(t *testing.T) {
	otherMetric := map[string]interface{}{
		"metadata": map[string]interface{}{"uuid": "other"},
		"config": map[string]interface{}{
			"sources": []interface{}{testSourceID},
			"table":   map[string]interface{}{"tableUuid": testTableUUID},
		},
	}
	for _, test := range []struct {
		name        string
		other       bool
		extra       string
		wantEnabled bool
	}{
		{name: "last metric on the table", extra: "auto_disable_table = true", wantEnabled: false},
		{name: "table still in use", other: true, extra: "auto_disable_table = true", wantEnabled: true},
		{name: "off by default", wantEnabled: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			fake := newFakeLightup(t)
			step := resource.TestStep{Config: fake.metricConfig("m", test.extra)}
			step.Check = func(*terraform.State) error {
				if test.other {
					fake.change(func() { fake.metrics["other"] = otherMetric })
				}
				return nil
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				CheckDestroy:             fake.checkDestroyed,
				Steps:                    []resource.TestStep{step},
			})
			if enabled := fake.tableEnabled(); enabled != test.wantEnabled {
				t.Errorf("table enabled = %t after destroy, want %t (writes: %v)", enabled, test.wantEnabled, fake.writes)
			}
		})
	}
}

func TestRefreshMetricModel_KeepsValuesTheServerOmits(t *testing.T) {
	data := MetricResourceModel{
		Name:          types.StringValue("m"),
		Type:          types.StringValue("metric"),
		QuerySQL:      types.StringValue("SELECT 2"),
		PollingWindow: types.StringValue("hour"),
		IsLive:        types.BoolValue(false),
	}
	if diags := refreshMetricModel(context.Background(), &data, map[string]interface{}{}); diags.HasError() {
		t.Fatal(diags)
	}
	if data.Name.ValueString() != "m" || data.QuerySQL.ValueString() != "SELECT 2" ||
		data.PollingWindow.ValueString() != "hour" || data.IsLive.ValueBool() {
		t.Errorf("values changed: %+v", data)
	}
}

func TestFindTableUUID(t *testing.T) {
	tables := []map[string]interface{}{
		{"uuid": "wrong-schema", "name": "orders", "schema_name": "archive"},
		{"uuid": "right", "name": "orders", "schema_name": "sales"},
	}
	if got := findTableUUID(tables, "sales", "orders"); got != "right" {
		t.Errorf("findTableUUID() = %q, want right", got)
	}
	if got := findTableUUID(tables, "sales", "missing"); got != "" {
		t.Errorf("findTableUUID() = %q, want empty", got)
	}
}

func TestIsNotFound(t *testing.T) {
	for text, want := range map[string]bool{
		"failed to get metric: request failed with status 404: gone":          true,
		"failed to get metric: request failed with status 400: no metric 404": false,
		"failed to refresh token: status code 404":                            false,
	} {
		if got := isNotFound(errors.New(text)); got != want {
			t.Errorf("isNotFound(%q) = %t, want %t", text, got, want)
		}
	}
	if isNotFound(nil) {
		t.Error("isNotFound(nil) = true, want false")
	}
}
