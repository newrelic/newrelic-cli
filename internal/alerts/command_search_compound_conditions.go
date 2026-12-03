package alerts

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	searchCompoundAccountID int
	searchCompoundCursor    string
)

var CmdSearchCompoundConditions = &cobra.Command{
	Use:   "search-compound-conditions",
	Short: "Search for compound alert conditions",
	Long:  "Search for compound alert conditions within a given New Relic account.",
	Example: `newrelic alerts search-compound-conditions --accountId 12345
  newrelic alerts search-compound-conditions --accountId 12345 --cursor "some-cursor"`,
	PreRun: client.RequireClient,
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
	CmdSearchCompoundConditions.Flags().StringVar(&searchCompoundCursor, "cursor", "", "Cursor for paginated results")
}
