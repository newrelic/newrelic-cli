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
	searchNrqlPolicyID  string
)

var CmdSearchNrqlConditionsQuery = &cobra.Command{
	Use:   "search-nrql-conditions-query",
	Short: "Search for NRQL alert conditions",
	Long:  "Search for NRQL alert conditions within a given New Relic account.",
	Example: `newrelic alerts search-nrql-conditions-query --accountId 12345
newrelic alerts search-nrql-conditions-query --accountId 12345 --name my-condition`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		searchCriteria := alerts.NrqlConditionsSearchCriteria{
			Name:     searchNrqlName,
			NameLike: searchNrqlNameLike,
			PolicyID: searchNrqlPolicyID,
		}
		result, err := client.NRClient.Alerts.SearchNrqlConditionsQueryWithContext(utils.SignalCtx, searchNrqlAccountID, searchCriteria)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdSearchNrqlConditionsQuery)
	CmdSearchNrqlConditionsQuery.Flags().IntVar(&searchNrqlAccountID, "accountId", 0, "The account ID to search NRQL conditions for")
	CmdSearchNrqlConditionsQuery.Flags().StringVar(&searchNrqlName, "name", "", "The name of the NRQL condition to search for")
	CmdSearchNrqlConditionsQuery.Flags().StringVar(&searchNrqlNameLike, "nameLike", "", "A partial name match for NRQL conditions")
	CmdSearchNrqlConditionsQuery.Flags().StringVar(&searchNrqlPolicyID, "policyId", "", "The policy ID to filter NRQL conditions by")
	utils.LogIfError(CmdSearchNrqlConditionsQuery.MarkFlagRequired("accountId"))
}
