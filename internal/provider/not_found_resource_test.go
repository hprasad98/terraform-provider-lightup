// Copyright (c) 2026 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	workspaceAddress  = "lightup_workspace.test"
	datasourceAddress = "lightup_datasource.test"
)

func (f *fakeLightup) workspaceResourceConfig() string {
	return f.providerConfig() + `
resource "lightup_workspace" "test" {
  name = "analytics"
}
`
}

func (f *fakeLightup) datasourceResourceConfig() string {
	return f.providerConfig() + fmt.Sprintf(`
resource "lightup_datasource" "test" {
  name         = "warehouse"
  workspace_id = %q
  connection_config = {
    type          = "databricks"
    workspace_url = "your-workspace.cloud.databricks.com"
    http_path     = "/sql/1.0/warehouses/your-warehouse-id"
    token         = "not-a-real-token"
    catalog       = "main"
  }
}
`, testWorkspaceID)
}

// checkGone fails when objects still holds id.
func (f *fakeLightup) checkGone(objects map[string]map[string]interface{}, id, kind string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		if _, ok := objects[id]; ok {
			return fmt.Errorf("%s %s is still on the server", kind, id)
		}
		return nil
	}
}

func TestWorkspaceResource_DeletedOutsideTerraform(t *testing.T) {
	fake := newFakeLightup(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             fake.checkGone(fake.workspaces, testNewWorkspaceID, "workspace"),
		Steps: []resource.TestStep{
			{
				Config: fake.workspaceResourceConfig(),
				Check:  resource.TestCheckResourceAttr(workspaceAddress, "id", testNewWorkspaceID),
			},
			{
				// Deleted outside Terraform: planned for creation, and destroy
				// does not fail on the missing workspace.
				PreConfig:          func() { fake.change(func() { delete(fake.workspaces, testNewWorkspaceID) }) },
				Config:             fake.workspaceResourceConfig(),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks:   expectAction(workspaceAddress, plancheck.ResourceActionCreate),
			},
		},
	})
}

func TestDatasourceResource_DeletedOutsideTerraform(t *testing.T) {
	fake := newFakeLightup(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             fake.checkGone(fake.datasources, testNewDatasourceID, "datasource"),
		Steps: []resource.TestStep{
			{
				Config: fake.datasourceResourceConfig(),
				Check:  resource.TestCheckResourceAttr(datasourceAddress, "uuid", testNewDatasourceID),
			},
			{
				// Deleted outside Terraform: planned for creation, and destroy
				// does not fail on the missing datasource.
				PreConfig:          func() { fake.change(func() { delete(fake.datasources, testNewDatasourceID) }) },
				Config:             fake.datasourceResourceConfig(),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks:   expectAction(datasourceAddress, plancheck.ResourceActionCreate),
			},
		},
	})
}

// Only a 404 means the object is gone: other errors must still fail the refresh.
func testOtherReadErrorsAreReported(t *testing.T, config func(*fakeLightup) string, wantError string) {
	fake := newFakeLightup(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(fake)},
			{
				PreConfig:   func() { fake.change(func() { fake.readStatus = http.StatusInternalServerError }) },
				Config:      config(fake),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(wantError),
			},
			{
				// Let the final destroy refresh succeed.
				PreConfig: func() { fake.change(func() { fake.readStatus = 0 }) },
				Config:    config(fake),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			if len(fake.workspaces)+len(fake.datasources) != 0 {
				return errors.New("workspace or datasource left on the server after destroy")
			}
			return nil
		},
	})
}

func TestWorkspaceResource_OtherReadErrorsAreReported(t *testing.T) {
	testOtherReadErrorsAreReported(t, (*fakeLightup).workspaceResourceConfig, `Unable to read workspace`)
}

func TestDatasourceResource_OtherReadErrorsAreReported(t *testing.T) {
	testOtherReadErrorsAreReported(t, (*fakeLightup).datasourceResourceConfig, `Could not read datasource`)
}
