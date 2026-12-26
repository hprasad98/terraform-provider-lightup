// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2025 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccWorkspaceDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceDataSourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.lightup_workspace.test", "name", "Test Workspace"),
					resource.TestCheckResourceAttrSet("data.lightup_workspace.test", "uuid"),
					resource.TestCheckResourceAttr("data.lightup_workspace.test", "active", "true"),
				),
			},
		},
	})
}

const testAccWorkspaceDataSourceConfig = `
data "lightup_workspace" "test" {
  name = "Test Workspace"
}
`
