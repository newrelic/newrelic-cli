package accountmanagement

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var CmdGetManagedAccounts = &cobra.Command{
	Use:   "get-managed-accounts",
	Short: "Get managed accounts",
	Long:  `Get managed accounts via the New Relic API.`,
	Example: `# Get managed accounts
newrelic accountmanagement get-managed-accounts`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.AccountManagement.GetManagedAccountsWithContext(utils.SignalCtx)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetManagedAccounts)
}
