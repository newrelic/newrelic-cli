package cloud

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/cloud"
)

var (
	configureIntegrationAccountID int
)

var CmdConfigureIntegration = &cobra.Command{
	Use:     "configure-integration",
	Short:   "Configure a cloud integration",
	Long:    "Configure a cloud integration for the specified New Relic account.",
	Example: `newrelic cloud configure-integration --accountId 12345`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		integrations := cloud.CloudIntegrationsInput{}
		result, err := client.NRClient.Cloud.CloudConfigureIntegrationWithContext(utils.SignalCtx, configureIntegrationAccountID, integrations)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdConfigureIntegration)
	CmdConfigureIntegration.Flags().IntVar(&configureIntegrationAccountID, "accountId", 0, "The New Relic account ID for the cloud integration")
	utils.LogIfError(CmdConfigureIntegration.MarkFlagRequired("accountId"))
}
