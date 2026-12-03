package alerts

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	searchCompoundAccountID int
)

var CmdSearchCompoundConditions = &cobra.Command{
	Use:     "search-compound-conditions",
	Short:   "Search compound alert conditions for an account",
	Long:    "Search compound alert conditions for a New Relic account, with optional filtering, sorting, and pagination.",
	Example: `newrelic alerts search-compound-conditions --accountId 12345`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Alerts.SearchCompoundConditionsWithContext(utils.SignalCtx, searchCompoundAccountID, nil, nil, nil)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdSearchCompoundConditions)
	CmdSearchCompoundConditions.Flags().IntVar(&searchCompoundAccountID, "accountId", 0, "The account ID to search compound conditions for")
	utils.LogIfError(CmdSearchCompoundConditions.MarkFlagRequired("accountId"))
}
