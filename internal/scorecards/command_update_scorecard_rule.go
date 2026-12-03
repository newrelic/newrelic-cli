package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateScorecardRuleID    string
	updateScorecardRuleName  string
	updateScorecardRuleQuery string
)

var CmdUpdateScorecardRule = &cobra.Command{
	Use:   "update-scorecard-rule",
	Short: "Update an existing scorecard rule entity",
	Long:  "Update an existing scorecard rule entity via the New Relic Scorecards API.",
	Example: `# Update a scorecard rule with a new name
newrelic scorecards update-scorecard-rule --id abc-123 --name my-updated-rule --query "SELECT count(*) FROM Transaction"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementScorecardRuleEntityUpdateInput{
			Name:  updateScorecardRuleName,
			Query: updateScorecardRuleQuery,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateScorecardRuleWithContext(utils.SignalCtx, updateScorecardRuleID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateScorecardRule)
	CmdUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleID, "id", "", "ID of the scorecard rule entity to update")
	CmdUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleName, "name", "", "New name for the scorecard rule entity")
	CmdUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleQuery, "query", "", "New NRQL query for the scorecard rule")
	utils.LogIfError(CmdUpdateScorecardRule.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateScorecardRule.MarkFlagRequired("name"))
}
