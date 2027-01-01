package provider

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/devopsarr/sonarr-go/sonarr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccImportListResource(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Unauthorized Create
			{
				Config:      testAccImportListResourceConfig("importListResourceTest", "false") + testUnauthorizedProvider,
				ExpectError: regexp.MustCompile("Client Error"),
			},
			// Create and Read testing
			{
				PreConfig: rootFolderDSInit,
				Config:    testAccImportListResourceConfig("importListResourceTest", "false"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sonarr_import_list.test", "season_folder", "false"),
					resource.TestCheckResourceAttr("sonarr_import_list.test", "search_for_missing_episodes", "false"),
					resource.TestCheckResourceAttrSet("sonarr_import_list.test", "id"),
				),
			},
			// Unauthorized Read
			{
				Config:      testAccImportListResourceConfig("importListResourceTest", "false") + testUnauthorizedProvider,
				ExpectError: regexp.MustCompile("Client Error"),
			},
			// Update and Read testing
			{
				Config: testAccImportListResourceConfig("importListResourceTest", "true"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sonarr_import_list.test", "season_folder", "true"),
					resource.TestCheckResourceAttr("sonarr_import_list.test", "search_for_missing_episodes", "true"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "sonarr_import_list.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccImportListResourceConfig(name, folder string) string {
	return fmt.Sprintf(`
	resource "sonarr_import_list" "test" {
		enable_automatic_add = false
		search_for_missing_episodes = %s
		season_folder = %s
		should_monitor = "all"
		series_type = "standard"
		root_folder_path = "/config"
		quality_profile_id = 1
		name = "%s"
		implementation = "SonarrImport"
    	config_contract = "SonarrSettings"
		base_url = "http://127.0.0.1:8989"
		api_key = "testAPIKey"
		tags = []
	}`, folder, folder, name)
}

func TestImportListSearchForMissingEpisodes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("read sets value when known and non-null", func(t *testing.T) {
		t.Parallel()

		for _, expected := range []bool{false, true} {
			var diags diag.Diagnostics

			model := ImportList{
				Tags:                     types.SetNull(types.Int64Type),
				SearchForMissingEpisodes: types.BoolValue(expected),
			}

			got := model.read(ctx, &diags)
			require.False(t, diags.HasError())
			assert.True(t, got.HasSearchForMissingEpisodes())
			assert.Equal(t, expected, got.GetSearchForMissingEpisodes())
		}
	})

	t.Run("read omits value when null or unknown", func(t *testing.T) {
		t.Parallel()

		for _, val := range []types.Bool{types.BoolNull(), types.BoolUnknown()} {
			var diags diag.Diagnostics

			model := ImportList{
				Tags:                     types.SetNull(types.Int64Type),
				SearchForMissingEpisodes: val,
			}

			got := model.read(ctx, &diags)
			require.False(t, diags.HasError())
			assert.False(t, got.HasSearchForMissingEpisodes())
		}
	})

	t.Run("write maps API response to state", func(t *testing.T) {
		t.Parallel()

		for _, expected := range []bool{false, true} {
			var diags diag.Diagnostics

			apiRes := sonarr.NewImportListResource()
			apiRes.SetSearchForMissingEpisodes(expected)

			var state ImportList
			state.write(ctx, apiRes, &diags)
			require.False(t, diags.HasError())
			assert.Equal(t, types.BoolValue(expected), state.SearchForMissingEpisodes)
		}
	})

	t.Run("getType includes search_for_missing_episodes", func(t *testing.T) {
		t.Parallel()

		objType, ok := ImportList{}.getType().(types.ObjectType)
		require.True(t, ok)
		assert.Equal(t, types.BoolType, objType.AttrTypes["search_for_missing_episodes"])
	})
}
