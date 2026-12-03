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
	updateSetupName      string
)

var CmdUpdateSetup = &cobra.Command{
	Use:     "update-setup",
	Short:   "Update a federated logs setup",
	Long:    "Update an existing federated logs setup for the specified account.",
	Example: "newrelic federatedlogs update-setup --accountId 12345 --id abc-123 --name my-setup",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := federatedlogs.FederatedLogsUpdateSetupInput{
			Name: updateSetupName,
		}
		result, err := client.NRClient.Federatedlogs.FederatedLogsUpdateSetupWithContext(utils.SignalCtx, updateSetupAccountID, updateSetupID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateSetup)
	CmdUpdateSetup.Flags().IntVar(&updateSetupAccountID, "accountId", 0, "The account ID for the setup")
	CmdUpdateSetup.Flags().StringVar(&updateSetupID, "id", "", "The ID of the setup to update")
	CmdUpdateSetup.Flags().StringVar(&updateSetupName, "name", "", "The name of the setup")
	utils.LogIfError(CmdUpdateSetup.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdUpdateSetup.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateSetup.MarkFlagRequired("name"))
}
