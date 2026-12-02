package federatedlogs

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/federatedlogs"
)

var (
	updateSetupAccountID int
	updateSetupID        string
)

var CmdUpdateSetup = &cobra.Command{
	Use:     "update-setup",
	Short:   "Update a federated logs setup",
	Long:    "Update an existing federated logs setup for the given account.",
	Example: `newrelic federatedlogs update-setup --accountId 12345 --id abc123`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := federatedlogs.FederatedLogsUpdateSetupInput{}
		result, err := client.NRClient.Federatedlogs.FederatedLogsUpdateSetupWithContext(utils.SignalCtx, updateSetupAccountID, updateSetupID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateSetup)
	CmdUpdateSetup.Flags().IntVar(&updateSetupAccountID, "accountId", 0, "Account ID for the federated logs setup")
	CmdUpdateSetup.Flags().StringVar(&updateSetupID, "id", "", "ID of the setup to update")
	utils.LogIfError(CmdUpdateSetup.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdUpdateSetup.MarkFlagRequired("id"))
}
