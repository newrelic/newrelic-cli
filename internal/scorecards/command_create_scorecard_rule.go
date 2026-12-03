package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	createScorecardRuleName        string
	createScorecardRuleAccountID   int
	createScorecardRuleScorecardID string
	createScorecardRuleQuery       string
)

var CmdCreateScorecardRule = &cobra.Command{
	Use:   "create-scorecard-rule",
	Short: "Create a new scorecard rule entity",
	Long:  "Create a new scorecard rule entity via the New Relic Scorecards API.",
	Example: `# Create a scorecard rule with a name and account ID
newrelic scorecards create-scorecard-rule --name my-rule --accountId 12345 --scorecardId abc-123 --query "SELECT count(*) FROM Transaction"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementScorecardRuleEntityCreateInput{
			Name:        createScorecardRuleName,
			AccountID:   createScorecardRuleAccountID,
			ScorecardID: createScorecardRuleScorecardID,
			Query:       createScorecardRuleQuery,
		}
		result, err := client.NRClient.Scorecards.EntityManagementCreateScorecardRuleWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateScorecardRule)
	CmdCreateScorecardRule.Flags().StringVar(&createScorecardRuleName, "name", "", "Name of the scorecard rule entity")
	CmdCreateScorecardRule.Flags().IntVar(&createScorecardRuleAccountID, "accountId", 0, "Account ID for the scorecard rule entity")
	CmdCreateScorecardRule.Flags().StringVar(&createScorecardRuleScorecardID, "scorecardId", "", "Scorecard ID to associate the rule with")
	CmdCreateScorecardRule.Flags().StringVar(&createScorecardRuleQuery, "query", "", "NRQL query for the scorecard rule")
	utils.LogIfError(CmdCreateScorecardRule.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateScorecardRule.MarkFlagRequired("scorecardId"))
}
