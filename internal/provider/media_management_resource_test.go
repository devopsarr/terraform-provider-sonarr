package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"testing"

	"github.com/devopsarr/sonarr-go/sonarr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	tftesting "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccMediaManagementResource(t *testing.T) {
	t.Parallel()

	tftesting.Test(t, tftesting.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []tftesting.TestStep{
			// Unauthorized Create
			{
				Config:      testAccMediaManagementResourceConfig("none", ".exe,.bat") + testUnauthorizedProvider,
				ExpectError: regexp.MustCompile("Client Error"),
			},
			// Create and Read testing
			{
				Config: testAccMediaManagementResourceConfig("none", ".exe,.bat"),
				Check: tftesting.ComposeAggregateTestCheckFunc(
					tftesting.TestCheckResourceAttr("sonarr_media_management.test", "file_date", "none"),
					tftesting.TestCheckResourceAttr("sonarr_media_management.test", "user_rejected_extensions", ".exe,.bat"),
					tftesting.TestCheckResourceAttrSet("sonarr_media_management.test", "id"),
				),
			},
			// Unauthorized Read
			{
				Config:      testAccMediaManagementResourceConfig("none", ".exe,.bat") + testUnauthorizedProvider,
				ExpectError: regexp.MustCompile("Client Error"),
			},
			// Update and Read testing
			{
				Config: testAccMediaManagementResourceConfig("localAirDate", ".exe,.bat,.zip"),
				Check: tftesting.ComposeAggregateTestCheckFunc(
					tftesting.TestCheckResourceAttr("sonarr_media_management.test", "file_date", "localAirDate"),
					tftesting.TestCheckResourceAttr("sonarr_media_management.test", "user_rejected_extensions", ".exe,.bat,.zip"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "sonarr_media_management.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestMediaManagementUserRejectedExtensions(t *testing.T) {
	t.Parallel()

	t.Run("resource and data source schemas expose user_rejected_extensions", func(t *testing.T) {
		t.Parallel()

		r := NewMediaManagementResource()
		var rResp resource.SchemaResponse
		r.Schema(context.Background(), resource.SchemaRequest{}, &rResp)
		require.False(t, rResp.Diagnostics.HasError())

		attr, ok := rResp.Schema.Attributes["user_rejected_extensions"]
		require.True(t, ok, "resource schema missing user_rejected_extensions")
		assert.True(t, attr.IsOptional())
		assert.True(t, attr.IsComputed())

		d := NewMediaManagementDataSource()
		var dResp datasource.SchemaResponse
		d.Schema(context.Background(), datasource.SchemaRequest{}, &dResp)
		require.False(t, dResp.Diagnostics.HasError())

		dAttr, ok := dResp.Schema.Attributes["user_rejected_extensions"]
		require.True(t, ok, "data source schema missing user_rejected_extensions")
		assert.True(t, dAttr.IsComputed())
	})

	t.Run("read and write round-trip userRejectedExtensions", func(t *testing.T) {
		t.Parallel()

		model := MediaManagement{
			ID:                     types.Int64Value(1),
			DownloadPropersRepacks: types.StringValue("preferAndUpgrade"),
			EpisodeTitleRequired:   types.StringValue("always"),
			FileDate:               types.StringValue("none"),
			RescanAfterRefresh:     types.StringValue("always"),
			UserRejectedExtensions: types.StringValue(".exe,.bat"),
		}

		apiReq := model.read()
		assert.True(t, apiReq.HasUserRejectedExtensions())
		assert.Equal(t, ".exe,.bat", apiReq.GetUserRejectedExtensions())

		raw, err := json.Marshal(apiReq)
		require.NoError(t, err)

		var payload map[string]any
		require.NoError(t, json.Unmarshal(raw, &payload))
		assert.Equal(t, ".exe,.bat", payload["userRejectedExtensions"])

		var apiResp sonarr.MediaManagementConfigResource
		require.NoError(t, json.Unmarshal(raw, &apiResp))

		var out MediaManagement
		out.write(&apiResp)
		assert.Equal(t, types.StringValue(".exe,.bat"), out.UserRejectedExtensions)
	})

	t.Run("read omits userRejectedExtensions when unknown or null", func(t *testing.T) {
		t.Parallel()

		for _, val := range []types.String{types.StringUnknown(), types.StringNull()} {
			model := MediaManagement{
				ID:                     types.Int64Value(1),
				UserRejectedExtensions: val,
			}

			apiReq := model.read()
			assert.False(t, apiReq.HasUserRejectedExtensions())

			raw, err := json.Marshal(apiReq)
			require.NoError(t, err)

			var payload map[string]any
			require.NoError(t, json.Unmarshal(raw, &payload))
			_, present := payload["userRejectedExtensions"]
			assert.False(t, present)
		}
	})

	t.Run("read sends explicit empty string to clear userRejectedExtensions", func(t *testing.T) {
		t.Parallel()

		model := MediaManagement{
			ID:                     types.Int64Value(1),
			UserRejectedExtensions: types.StringValue(""),
		}

		apiReq := model.read()
		assert.True(t, apiReq.HasUserRejectedExtensions())
		assert.Equal(t, "", apiReq.GetUserRejectedExtensions())
	})
}

func testAccMediaManagementResourceConfig(date, rejectedExtensions string) string {
	return fmt.Sprintf(`
	resource "sonarr_media_management" "test" {
		unmonitor_previous_episodes = true
		hardlinks_copy              = true
		create_empty_folders        = true
		delete_empty_folders        = true
		enable_media_info           = true
		import_extra_files          = true
		set_permissions             = true
		skip_free_space_check       = true
		minimum_free_space          = 100
		recycle_bin_days            = 7
		chmod_folder                = "755"
		chown_group                 = "arrs"
		download_propers_repacks    = "preferAndUpgrade"
		episode_title_required      = "always"
		extra_file_extensions       = "srt,info"
		user_rejected_extensions    = "%s"
		file_date                   = "%s"
		recycle_bin_path            = ""
		rescan_after_refresh        = "always"
	}`, rejectedExtensions, date)
}
