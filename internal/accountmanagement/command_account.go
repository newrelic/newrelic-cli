package accountmanagement

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	accountID int
)

var CmdAccountManagementAccount = &cobra.Command{
	Use:   "account",
	Short: "Account accountmanagement",
	Long:  `Account accountmanagement via the New Relic API.`,
	Example: `# Account accountmanagement
newrelic accountmanagement account

# Account with --id
newrelic accountmanagement account --id 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.AccountManagement.AccountManagementCancelAccountWithContext(utils.SignalCtx, accountID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAccountManagementAccount)
	CmdAccountManagementAccount.Flags().IntVar(&accountID, "id", 0, "id")
	utils.LogIfError(CmdAccountManagementAccount.MarkFlagRequired("id"))
}
