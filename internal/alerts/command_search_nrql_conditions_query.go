package alerts

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/alerts"
)

var (
	searchNrqlAccountID  int
	searchNrqlName       string
	searchNrqlNameLike   string
	searchNrqlIDs        []string
)

var CmdSearchNrqlConditionsQuery = &cobra.Command{
	Use:   "search-nrql-conditions-query",
	Short: "Search for NRQL alert conditions",
	Long:  "Search for NRQL alert conditions within a given New Relic account using search criteria.",
	Example: `newrelic alerts search-nrql-conditions-query --accountId 12345 --ids "abc123"
  newrelic alerts search-nrql-conditions-query --accountId 12345 --ids "abc123" --name "my condition"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		searchCriteria := alerts.NrqlConditionsSearchCriteria{
			IDs:      searchNrqlIDs,
			Name:     searchNrqlName,
			NameLike: searchNrqlNameLike,
		}
		result, err := client.NRClient.Alerts.SearchNrqlConditionsQueryWithContext(utils.SignalCtx, searchNrqlAccountID, searchCriteria)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdSearchNrqlConditionsQuery)
	CmdSearchNrqlConditionsQuery.Flags().IntVar(&searchNrqlAccountID, "accountId", 0, "The account ID to search NRQL conditions for")
	utils.LogIfError(CmdSearchNrqlConditionsQuery.MarkFlagRequired("accountId"))
	CmdSearchNrqlConditionsQuery.Flags().StringSliceVar(&searchNrqlIDs, "ids", []string{}, "List of condition IDs to filter by")
	utils.LogIfError(CmdSearchNrqlConditionsQuery.MarkFlagRequired("ids"))
	CmdSearchNrqlConditionsQuery.Flags().StringVar(&searchNrqlName, "name", "", "Filter conditions by exact name")
	CmdSearchNrqlConditionsQuery.Flags().StringVar(&searchNrqlNameLike, "nameLike", "", "Filter conditions by name pattern")
}
