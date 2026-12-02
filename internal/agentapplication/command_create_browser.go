package agentapplication

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/agentapplications"
)

var (
	createBrowserAccountID                 int
	createBrowserName                      string
	createBrowserCookiesEnabled            bool
	createBrowserDistributedTracingEnabled bool
	createBrowserLoaderType                string
)

var CmdCreateBrowser = &cobra.Command{
	Use:     "create-browser",
	Short:   "Create a new Browser application",
	Long:    "Create a new Browser application in New Relic for the specified account.",
	Example: "newrelic agentapplication create-browser --accountId 12345 --name my-browser-app --loaderType SPA",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		settings := agentapplications.AgentApplicationBrowserSettingsInput{}

		if cmd.Flags().Changed("cookiesEnabled") {
			settings.CookiesEnabled = &createBrowserCookiesEnabled
		}
		if cmd.Flags().Changed("distributedTracingEnabled") {
			settings.DistributedTracingEnabled = &createBrowserDistributedTracingEnabled
		}
		if cmd.Flags().Changed("loaderType") {
			settings.LoaderType = agentapplications.AgentApplicationBrowserLoader(createBrowserLoaderType)
		}

		result, err := client.NRClient.AgentApplications.AgentApplicationCreateBrowserWithContext(
			utils.SignalCtx,
			createBrowserAccountID,
			createBrowserName,
			settings,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateBrowser)

	CmdCreateBrowser.Flags().IntVar(&createBrowserAccountID, "accountId", 0, "The account ID in which to create the Browser application")
	CmdCreateBrowser.Flags().StringVar(&createBrowserName, "name", "", "The name of the Browser application")
	CmdCreateBrowser.Flags().BoolVar(&createBrowserCookiesEnabled, "cookiesEnabled", false, "Whether cookies are enabled for the Browser application")
	CmdCreateBrowser.Flags().BoolVar(&createBrowserDistributedTracingEnabled, "distributedTracingEnabled", false, "Whether distributed tracing is enabled for the Browser application")
	CmdCreateBrowser.Flags().StringVar(&createBrowserLoaderType, "loaderType", "", "The loader type for the Browser application (e.g. SPA, PRO, LITE)")

	utils.LogIfError(CmdCreateBrowser.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdCreateBrowser.MarkFlagRequired("name"))
}
