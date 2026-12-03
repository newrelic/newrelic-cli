package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateScorecardRuleID   string
	updateScorecardRuleName string
)

var CmdScorecardsUpdateScorecardRule = &cobra.Command{
	Use:   "update-scorecard-rule",
	Short: "Update an existing scorecard rule entity",
	Long:  "Update an existing scorecard rule entity via the New Relic Scorecards API.",
	Example: `# Update a scorecard rule entity
newrelic scorecards update-scorecard-rule --id <scorecardRuleID> --name my-rule`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementScorecardRuleEntityUpdateInput{
			Name: updateScorecardRuleName,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateScorecardRuleWithContext(utils.SignalCtx, updateScorecardRuleID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsUpdateScorecardRule)
	CmdScorecardsUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleID, "id", "", "ID of the scorecard rule entity to update")
	CmdScorecardsUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleName, "name", "", "New name for the scorecard rule entity")
	utils.LogIfError(CmdScorecardsUpdateScorecardRule.MarkFlagRequired("id"))
	utils.LogIfError(CmdScorecardsUpdateScorecardRule.MarkFlagRequired("name"))
}
