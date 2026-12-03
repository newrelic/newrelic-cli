package agentapplication

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/agentapplications"
)

var (
	createBrowserAccountID             int
	createBrowserName                  string
	createBrowserCookiesEnabled        bool
	createBrowserDistributedTracing    bool
	createBrowserLoaderType            string
	createBrowserCookiesEnabledSet     bool
	createBrowserDistributedTracingSet bool
)

var CmdCreateBrowser = &cobra.Command{
	Use:     "createBrowser",
	Short:   "Create a new Browser agent application",
	Long:    "Create a new Browser agent application in the specified New Relic account.",
	Example: "newrelic agentapplication createBrowser --accountId 12345 --name my-browser-app --loaderType SPA",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		settings := agentapplications.AgentApplicationBrowserSettingsInput{}

		if cmd.Flags().Changed("cookiesEnabled") {
			settings.CookiesEnabled = &createBrowserCookiesEnabled
		}
		if cmd.Flags().Changed("distributedTracingEnabled") {
			settings.DistributedTracingEnabled = &createBrowserDistributedTracing
		}
		if cmd.Flags().Changed("loaderType") {
			settings.LoaderType = agentapplications.AgentApplicationBrowserLoader(createBrowserLoaderType)
		}

		result, err := client.NRClient.AgentApplications.AgentApplicationCreateBrowserWithContext(utils.SignalCtx, createBrowserAccountID, createBrowserName, settings)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateBrowser)
	CmdCreateBrowser.Flags().IntVar(&createBrowserAccountID, "accountId", 0, "The account ID in which to create the Browser application")
	CmdCreateBrowser.Flags().StringVar(&createBrowserName, "name", "", "The name of the Browser application")
	CmdCreateBrowser.Flags().BoolVar(&createBrowserCookiesEnabled, "cookiesEnabled", false, "Whether cookies are enabled for the Browser application")
	CmdCreateBrowser.Flags().BoolVar(&createBrowserDistributedTracing, "distributedTracingEnabled", false, "Whether distributed tracing is enabled for the Browser application")
	CmdCreateBrowser.Flags().StringVar(&createBrowserLoaderType, "loaderType", "", "The loader type for the Browser application (e.g. SPA, PRO, LITE)")
	utils.LogIfError(CmdCreateBrowser.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdCreateBrowser.MarkFlagRequired("name"))
}
