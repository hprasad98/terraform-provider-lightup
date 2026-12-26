// Copyright (c) 2026 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	schemaAddress = "lightup_schema.test"
	tableAddress  = "lightup_table.test"
)

func (f *fakeLightup) providerConfig() string {
	return fmt.Sprintf(`
provider "lightup" {
  base_url      = %q
  refresh_token = "not-a-real-token"
}
`, f.url)
}

// schemaResourceConfig returns a configuration with a lightup_schema for the
// schema called name.
func (f *fakeLightup) schemaResourceConfig(name string, enabled bool) string {
	return f.providerConfig() + fmt.Sprintf(`
resource "lightup_schema" "test" {
  workspace_id = %q
  source_id    = %q
  schema_name  = %q
  enabled      = %t
}
`, testWorkspaceID, testSourceID, name, enabled)
}

// tableResourceConfig returns a configuration with a lightup_table for sales.orders.
// extra holds further attributes of the table.
func (f *fakeLightup) tableResourceConfig(enabled bool, extra string) string {
	return f.providerConfig() + fmt.Sprintf(`
resource "lightup_table" "test" {
  workspace_id = %q
  source_id    = %q
  schema_name  = "sales"
  table_name   = "orders"
  enabled      = %t
  %s
}
`, testWorkspaceID, testSourceID, enabled, extra)
}

// checkServer runs check with the server locked.
func (f *fakeLightup) checkServer(check func() error) resource.TestCheckFunc {
	return func(*terraform.State) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		return check()
	}
}

func (f *fakeLightup) checkSchemaEnabled(want bool) resource.TestCheckFunc {
	return f.checkServer(func() error {
		if got, _ := f.schemaConfig["enabled"].(bool); got != want {
			return fmt.Errorf("schema enabled on the server = %t, want %t", got, want)
		}
		return nil
	})
}

func (f *fakeLightup) checkTableEnabled(want bool) resource.TestCheckFunc {
	return f.checkServer(func() error {
		if got, _ := f.tableConfig["enabled"].(bool); got != want {
			return fmt.Errorf("table enabled on the server = %t, want %t", got, want)
		}
		return nil
	})
}

func expectAction(address string, action plancheck.ResourceActionType) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, action)}}
}

func TestSchemaResource_Lifecycle(t *testing.T) {
	fake := newFakeLightup(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			return fake.checkSchemaEnabled(false)(nil)
		},
		Steps: []resource.TestStep{
			{
				Config: fake.schemaResourceConfig("sales", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					// The archive schema comes first in the list: the lookup must use the name.
					resource.TestCheckResourceAttr(schemaAddress, "schema_uuid", testSchemaUUID),
					resource.TestCheckResourceAttr(schemaAddress, "enabled", "true"),
					fake.checkSchemaEnabled(true),
				),
			},
			{
				Config: fake.schemaResourceConfig("sales", false),
				Check:  fake.checkSchemaEnabled(false),
			},
			{
				ResourceName:      schemaAddress,
				ImportState:       true,
				ImportStateId:     testWorkspaceID + "/" + testSourceID + "/" + testSchemaUUID,
				ImportStateVerify: true,
			},
			{
				ResourceName:  schemaAddress,
				ImportState:   true,
				ImportStateId: testSchemaUUID,
				ExpectError:   regexp.MustCompile(`Invalid Import ID`),
			},
			{
				Config:             fake.schemaResourceConfig("archive", false),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks:   expectAction(schemaAddress, plancheck.ResourceActionReplace),
			},
		},
	})
}

func TestSchemaResource_Drift(t *testing.T) {
	fake := newFakeLightup(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: fake.schemaResourceConfig("sales", true)},
			{
				// Turned off outside Terraform: the next apply turns it on again.
				PreConfig: func() { fake.change(func() { fake.schemaConfig["enabled"] = false }) },
				Config:    fake.schemaResourceConfig("sales", true),
				Check:     fake.checkSchemaEnabled(true),
			},
			{
				// Removed outside Terraform: planned for creation, and destroy
				// does not fail on the missing schema.
				PreConfig:          func() { fake.change(func() { fake.schemaGone = true }) },
				Config:             fake.schemaResourceConfig("sales", true),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks:   expectAction(schemaAddress, plancheck.ResourceActionCreate),
			},
		},
	})
}

func TestSchemaResource_NotFound(t *testing.T) {
	fake := newFakeLightup(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      fake.schemaResourceConfig("missing", true),
				ExpectError: regexp.MustCompile(`Schema "missing" not found`),
			},
		},
	})
}

func TestTableResource_Lifecycle(t *testing.T) {
	fake := newFakeLightup(t)
	fake.change(func() { fake.tableConfig["serverSetting"] = "keep me" })
	timeRange := `
  query_scope      = "timeRange"
  timestamp_column = "ts"
  collection_mode  = "scheduled"
`
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			return fake.checkTableEnabled(false)(nil)
		},
		Steps: []resource.TestStep{
			{
				Config: fake.tableResourceConfig(true, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tableAddress, "table_uuid", testTableUUID),
					resource.TestCheckResourceAttr(tableAddress, "query_scope", "fullTable"),
					resource.TestCheckResourceAttr(tableAddress, "collection_mode", "triggered"),
					resource.TestCheckNoResourceAttr(tableAddress, "timestamp_column"),
					fake.checkTableEnabled(true),
					fake.checkServer(func() error {
						if fake.tableConfig["serverSetting"] != "keep me" || fake.tableConfig["timezone"] != "UTC" {
							return fmt.Errorf("unexpected table config: %v", fake.tableConfig)
						}
						return nil
					}),
				),
			},
			{
				Config: fake.tableResourceConfig(true, timeRange),
				Check: fake.checkServer(func() error {
					mode, _ := fake.tableConfig["collectionMode"].(map[string]interface{})
					if fake.tableConfig["queryScope"] != "timeRange" || fake.tableConfig["timestampColumn"] != "ts" || mode["type"] != "scheduled" {
						return fmt.Errorf("unexpected table config: %v", fake.tableConfig)
					}
					return nil
				}),
			},
			{
				// Settings left out of the configuration keep their value in Lightup.
				Config: fake.tableResourceConfig(false, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tableAddress, "query_scope", "timeRange"),
					resource.TestCheckResourceAttr(tableAddress, "timestamp_column", "ts"),
					fake.checkTableEnabled(false),
				),
			},
			{
				ResourceName:      tableAddress,
				ImportState:       true,
				ImportStateId:     testWorkspaceID + "/" + testSourceID + "/" + testTableUUID,
				ImportStateVerify: true,
			},
			{
				// The same table name in another schema is another table.
				Config:             strings.Replace(fake.tableResourceConfig(false, ""), `"sales"`, `"archive"`, 1),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks:   expectAction(tableAddress, plancheck.ResourceActionReplace),
			},
		},
	})
}

func TestTableResource_Drift(t *testing.T) {
	fake := newFakeLightup(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: fake.tableResourceConfig(true, `collection_mode = "triggered"`)},
			{
				// Changed outside Terraform: the next apply restores the configuration.
				PreConfig: func() {
					fake.change(func() {
						fake.tableConfig["enabled"] = false
						fake.tableConfig["collectionMode"] = map[string]interface{}{"type": "scheduled"}
					})
				},
				Config: fake.tableResourceConfig(true, `collection_mode = "triggered"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					fake.checkTableEnabled(true),
					resource.TestCheckResourceAttr(tableAddress, "collection_mode", "triggered"),
				),
			},
			{
				// Removed outside Terraform: planned for creation, and destroy
				// does not fail on the missing table.
				PreConfig:          func() { fake.change(func() { fake.tableGone = true }) },
				Config:             fake.tableResourceConfig(true, `collection_mode = "triggered"`),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks:   expectAction(tableAddress, plancheck.ResourceActionCreate),
			},
		},
	})
}

func TestTableResource_TimeRangeNeedsTimestampColumn(t *testing.T) {
	fake := newFakeLightup(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      fake.tableResourceConfig(true, `query_scope = "timeRange"`),
				ExpectError: regexp.MustCompile(`timestamp_column is required`),
			},
		},
	})
}

func TestFindSchemaUUID(t *testing.T) {
	schemas := []map[string]interface{}{
		{"uuid": "a", "name": "archive"},
		{"id": "b", "schemaName": "sales"},
	}
	if got := findSchemaUUID(schemas, "sales"); got != "b" {
		t.Errorf("findSchemaUUID(sales) = %q, want b", got)
	}
	if got := findSchemaUUID(schemas, "missing"); got != "" {
		t.Errorf("findSchemaUUID(missing) = %q, want empty", got)
	}
}

func TestParseProfileImportID(t *testing.T) {
	workspaceID, sourceID, uuid, err := parseProfileImportID("w/s/u", "table")
	if err != nil || workspaceID != "w" || sourceID != "s" || uuid != "u" {
		t.Errorf("parseProfileImportID(w/s/u) = %q, %q, %q, %v", workspaceID, sourceID, uuid, err)
	}
	for _, id := range []string{"", "u", "w/u", "w//u", "w/s/u/x"} {
		if _, _, _, err := parseProfileImportID(id, "table"); err == nil {
			t.Errorf("parseProfileImportID(%q) returned no error", id)
		}
	}
}
