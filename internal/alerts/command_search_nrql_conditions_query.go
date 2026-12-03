package alerts

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/alerts"
)

var (
	searchNrqlAccountID int
	searchNrqlName      string
	searchNrqlNameLike  string
	searchNrqlIDs       []string
)

var CmdSearchNrqlConditionsQuery = &cobra.Command{
	Use:   "search-nrql-conditions-query",
	Short: "Search NRQL alert conditions for an account",
	Long:  "Search NRQL alert conditions for a New Relic account using search criteria such as IDs, name, or name pattern.",
	Example: `newrelic alerts search-nrql-conditions-query --accountId 12345 --ids "condition-1,condition-2"
newrelic alerts search-nrql-conditions-query --accountId 12345 --nameLike "my condition"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		searchCriteria := alerts.NrqlConditionsSearchCriteria{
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
	CmdSearchNrqlConditionsQuery.Flags().StringSliceVar(&searchNrqlIDs, "ids", []string{}, "A list of condition IDs to filter by")
	CmdSearchNrqlConditionsQuery.Flags().StringVar(&searchNrqlName, "name", "", "The name of the condition to filter by")
	CmdSearchNrqlConditionsQuery.Flags().StringVar(&searchNrqlNameLike, "nameLike", "", "A name pattern to filter conditions by")
}
