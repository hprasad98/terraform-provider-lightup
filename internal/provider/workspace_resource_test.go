// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2025 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccWorkspaceResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceResourceConfig("test-workspace"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("lightup_workspace.test", "name", "test-workspace"),
					resource.TestCheckResourceAttrSet("lightup_workspace.test", "id"),
					resource.TestCheckResourceAttr("lightup_workspace.test", "active", "true"),
				),
			},
			{
				Config: testAccWorkspaceResourceConfig("test-workspace-updated"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("lightup_workspace.test", "name", "test-workspace-updated"),
					resource.TestCheckResourceAttrSet("lightup_workspace.test", "id"),
				),
			},
		},
	})
}

func testAccWorkspaceResourceConfig(name string) string {
	return fmt.Sprintf(`
resource "lightup_workspace" "test" {
  name = %[1]q
}
`, name)
}
