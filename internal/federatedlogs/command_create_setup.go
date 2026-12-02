package federatedlogs

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/federatedlogs"
)

var (
	createSetupAccountID int
)

var CmdCreateSetup = &cobra.Command{
	Use:     "create-setup",
	Short:   "Create a federated logs setup",
	Long:    "Create a new federated logs setup for the given account.",
	Example: `newrelic federatedlogs create-setup --accountId 12345`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := federatedlogs.FederatedLogsCreateSetupInput{}
		result, err := client.NRClient.Federatedlogs.FederatedLogsCreateSetupWithContext(utils.SignalCtx, createSetupAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateSetup)
	CmdCreateSetup.Flags().IntVar(&createSetupAccountID, "accountId", 0, "Account ID for the federated logs setup")
	utils.LogIfError(CmdCreateSetup.MarkFlagRequired("accountId"))
}
