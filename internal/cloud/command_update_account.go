package cloud

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/cloud"
)

var (
	updateAccountAccountID       int
	updateAccountLinkedAccountId int
	updateAccountName            string
)

var CmdUpdateAccount = &cobra.Command{
	Use:     "update-account",
	Short:   "Update a linked cloud account",
	Long:    "Update a linked cloud account associated with the specified New Relic account.",
	Example: `newrelic cloud update-account --accountId 12345 --linkedAccountId 67890 --name my-updated-account`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accounts := cloud.CloudUpdateCloudAccountsInput{
			Aws: []cloud.CloudAwsUpdateAccountInput{
				{
					LinkedAccountId: updateAccountLinkedAccountId,
					Name:            updateAccountName,
				},
			},
		}

		result, err := client.NRClient.Cloud.CloudUpdateAccountWithContext(utils.SignalCtx, updateAccountAccountID, accounts)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateAccount)

	CmdUpdateAccount.Flags().IntVar(&updateAccountAccountID, "accountId", 0, "The New Relic account ID")
	utils.LogIfError(CmdUpdateAccount.MarkFlagRequired("accountId"))

	CmdUpdateAccount.Flags().IntVar(&updateAccountLinkedAccountId, "linkedAccountId", 0, "The linked cloud account ID to update")
	utils.LogIfError(CmdUpdateAccount.MarkFlagRequired("linkedAccountId"))

	CmdUpdateAccount.Flags().StringVar(&updateAccountName, "name", "", "The new name to assign to the linked cloud account")
}
