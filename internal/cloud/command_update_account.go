package cloud

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/cloud"
)

var (
	updateAccountID     int
	updateAccountsInput cloud.CloudUpdateCloudAccountsInput
)

var CmdUpdateAccount = &cobra.Command{
	Use:     "update-account",
	Short:   "Update a linked cloud account",
	Long:    "Update a linked cloud account for the specified New Relic account.",
	Example: "newrelic cloud update-account --accountId 12345",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Cloud.CloudUpdateAccountWithContext(utils.SignalCtx, updateAccountID, updateAccountsInput)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateAccount)
	CmdUpdateAccount.Flags().IntVar(&updateAccountID, "accountId", 0, "The New Relic account ID")
	utils.LogIfError(CmdUpdateAccount.MarkFlagRequired("accountId"))
}
