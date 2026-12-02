package alerts

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/alerts"
)

var (
	searchAccountID int
	searchIDs       []string
	searchName      string
	searchNameLike  string
)

var CmdAlertsSearch = &cobra.Command{
	Use:   "search",
	Short: "Search alerts",
	Long:  `Search alerts via the New Relic API.`,
	Example: `# Search alerts
newrelic alerts search

# Search with --accountId
newrelic alerts search --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := alerts.AlertsPoliciesSearchCriteriaInput{
			IDs:      searchIDs,
			Name:     searchName,
			NameLike: searchNameLike,
		}
		result, err := client.NRClient.Alerts.QueryPolicySearchWithContext(utils.SignalCtx, searchAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAlertsSearch)
	CmdAlertsSearch.Flags().IntVar(&searchAccountID, "accountId", 0, "accountId")
	CmdAlertsSearch.Flags().StringSliceVar(&searchIDs, "ids", nil, "the list of policy ids to return")
	CmdAlertsSearch.Flags().StringVar(&searchName, "name", "", "exact name of the policy")
	CmdAlertsSearch.Flags().StringVar(&searchNameLike, "nameLike", "", "string to partially match a policy name")
	utils.LogIfError(CmdAlertsSearch.MarkFlagRequired("accountId"))
}
