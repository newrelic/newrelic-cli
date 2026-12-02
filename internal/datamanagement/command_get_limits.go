package datamanagement

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getAccountID int
)

var CmdDataManagementGetLimits = &cobra.Command{
	Use:   "get-limits",
	Short: "Get datamanagement",
	Long:  `Get datamanagement via the New Relic API.`,
	Example: `# Get datamanagement
newrelic datamanagement get

# Get with --accountId
newrelic datamanagement get --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.DataManagement.GetLimitsWithContext(utils.SignalCtx, getAccountID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDataManagementGetLimits)
	CmdDataManagementGetLimits.Flags().IntVar(&getAccountID, "accountId", 0, "accountId")
	utils.LogIfError(CmdDataManagementGetLimits.MarkFlagRequired("accountId"))
}
