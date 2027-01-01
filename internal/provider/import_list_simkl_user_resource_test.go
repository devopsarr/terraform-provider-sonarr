package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccImportListSimklUserResource(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Unauthorized Create
			{
				Config:      testAccImportListSimklUserResourceConfig("resourceSimklUserTest", "false") + testUnauthorizedProvider,
				ExpectError: regexp.MustCompile("Client Error"),
			},
			// Create and Read testing
			{
				PreConfig: rootFolderDSInit,
				Config:    testAccImportListSimklUserResourceConfig("resourceSimklUserTest", "false"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sonarr_import_list_simkl_user.test", "season_folder", "false"),
					resource.TestCheckResourceAttr("sonarr_import_list_simkl_user.test", "search_for_missing_episodes", "false"),
					resource.TestCheckResourceAttrSet("sonarr_import_list_simkl_user.test", "id"),
				),
			},
			// Unauthorized Read
			{
				Config:      testAccImportListSimklUserResourceConfig("resourceSimklUserTest", "false") + testUnauthorizedProvider,
				ExpectError: regexp.MustCompile("Client Error"),
			},
			// Update and Read testing
			{
				Config: testAccImportListSimklUserResourceConfig("resourceSimklUserTest", "true"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sonarr_import_list_simkl_user.test", "season_folder", "true"),
					resource.TestCheckResourceAttr("sonarr_import_list_simkl_user.test", "search_for_missing_episodes", "true"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "sonarr_import_list_simkl_user.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccImportListSimklUserResourceConfig(name, folder string) string {
	return fmt.Sprintf(`
	resource "sonarr_import_list_simkl_user" "test" {
		enable_automatic_add = false
		search_for_missing_episodes = %s
		season_folder = %s
		should_monitor = "all"
		series_type = "standard"
		root_folder_path = "/config"
		quality_profile_id = 1
		name = "%s"
		access_token = "Token"
		list_type = 0
		tags = []
	}`, folder, folder, name)
}
