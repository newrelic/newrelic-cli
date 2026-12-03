package agentapplicationsettings

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/agentapplications"
	"github.com/newrelic/newrelic-client-go/v2/pkg/common"
)

var (
	updateGUID  string
	updateAlias string
	updateName  string

	// ApmConfig fields
	updateApmApdexTarget            float64
	updateApmUseServerSideConfig    bool
	updateApmUseServerSideConfigSet bool

	// BrowserConfig fields
	updateBrowserApdexTarget float64

	// JFR fields
	updateJfrEnabled    bool
	updateJfrEnabledSet bool
)

var CmdSettingsUpdate = &cobra.Command{
	Use:   "update",
	Short: "Update agent application settings",
	Long:  "Update the settings for an existing New Relic agent application by GUID.",
	Example: `newrelic agentapplicationsettings update --guid <GUID> --alias myApp
newrelic agentapplicationsettings update --guid <GUID> --name myApp --apmApdexTarget 0.5`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		settings := agentapplications.AgentApplicationSettingsUpdateInput{}

		if cmd.Flags().Changed("alias") {
			settings.Alias = updateAlias
		}

		if cmd.Flags().Changed("name") {
			settings.Name = updateName
		}

		if cmd.Flags().Changed("apmApdexTarget") || cmd.Flags().Changed("useServerSideConfig") {
			apmConfig := &agentapplications.AgentApplicationSettingsApmConfigInput{}
			if cmd.Flags().Changed("apmApdexTarget") {
				apmConfig.ApdexTarget = updateApmApdexTarget
			}
			if cmd.Flags().Changed("useServerSideConfig") {
				apmConfig.UseServerSideConfig = &updateApmUseServerSideConfig
			}
			settings.ApmConfig = apmConfig
		}

		if cmd.Flags().Changed("browserApdexTarget") {
			browserConfig := &agentapplications.AgentApplicationSettingsBrowserConfigInput{}
			browserConfig.ApdexTarget = updateBrowserApdexTarget
			settings.BrowserConfig = browserConfig
		}

		if cmd.Flags().Changed("jfrEnabled") {
			jfr := &agentapplications.AgentApplicationSettingsJfrInput{}
			jfr.Enabled = updateJfrEnabled
			settings.Jfr = jfr
		}

		result, err := client.NRClient.AgentApplications.AgentApplicationSettingsUpdateWithContext(
			utils.SignalCtx,
			common.EntityGUID(updateGUID),
			settings,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdSettingsUpdate)

	CmdSettingsUpdate.Flags().StringVar(&updateGUID, "guid", "", "The GUID of the agent application to update")
	utils.LogIfError(CmdSettingsUpdate.MarkFlagRequired("guid"))

	CmdSettingsUpdate.Flags().StringVar(&updateAlias, "alias", "", "The alias for the agent application")
	CmdSettingsUpdate.Flags().StringVar(&updateName, "name", "", "The name of the agent application")

	// ApmConfig flags
	CmdSettingsUpdate.Flags().Float64Var(&updateApmApdexTarget, "apmApdexTarget", 0, "The Apdex target for APM config")
	CmdSettingsUpdate.Flags().BoolVar(&updateApmUseServerSideConfig, "useServerSideConfig", false, "Whether to use server-side config for APM")

	// BrowserConfig flags
	CmdSettingsUpdate.Flags().Float64Var(&updateBrowserApdexTarget, "browserApdexTarget", 0, "The Apdex target for browser config")

	// JFR flags
	CmdSettingsUpdate.Flags().BoolVar(&updateJfrEnabled, "jfrEnabled", false, "Whether JFR is enabled")
}
