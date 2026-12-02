package agentapplication

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/agentapplications"
	"github.com/newrelic/newrelic-client-go/v2/pkg/common"
)

var (
	enableApmBrowserGUID                      string
	enableApmBrowserCookiesEnabled            bool
	enableApmBrowserDistributedTracingEnabled bool
	enableApmBrowserLoaderType                string
)

var CmdEnableApmBrowser = &cobra.Command{
	Use:   "enable-apm-browser",
	Short: "Enable Browser monitoring on an APM application",
	Long:  "Enable Browser monitoring on an existing APM agent application in New Relic.",
	Example: `newrelic agentapplication enable-apm-browser --guid MXxBUE18QVBQTElDQVRJT058MTIzNDU
newrelic agentapplication enable-apm-browser --guid MXxBUE18QVBQTElDQVRJT058MTIzNDU --loaderType SPA`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		settings := agentapplications.AgentApplicationBrowserSettingsInput{}

		if cmd.Flags().Changed("cookiesEnabled") {
			settings.CookiesEnabled = &enableApmBrowserCookiesEnabled
		}
		if cmd.Flags().Changed("distributedTracingEnabled") {
			settings.DistributedTracingEnabled = &enableApmBrowserDistributedTracingEnabled
		}
		if cmd.Flags().Changed("loaderType") {
			settings.LoaderType = agentapplications.AgentApplicationBrowserLoader(enableApmBrowserLoaderType)
		}

		result, err := client.NRClient.AgentApplications.AgentApplicationEnableApmBrowserWithContext(
			utils.SignalCtx,
			common.EntityGUID(enableApmBrowserGUID),
			settings,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdEnableApmBrowser)

	CmdEnableApmBrowser.Flags().StringVar(&enableApmBrowserGUID, "guid", "", "The entity GUID of the APM application on which to enable Browser monitoring")
	utils.LogIfError(CmdEnableApmBrowser.MarkFlagRequired("guid"))

	CmdEnableApmBrowser.Flags().BoolVar(&enableApmBrowserCookiesEnabled, "cookiesEnabled", false, "Enable cookies for Browser monitoring")
	CmdEnableApmBrowser.Flags().BoolVar(&enableApmBrowserDistributedTracingEnabled, "distributedTracingEnabled", false, "Enable distributed tracing for Browser monitoring")
	CmdEnableApmBrowser.Flags().StringVar(&enableApmBrowserLoaderType, "loaderType", "", "The Browser loader type (e.g. SPA, PRO, LITE)")
}
