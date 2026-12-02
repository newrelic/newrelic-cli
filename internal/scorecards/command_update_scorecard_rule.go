package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/servicearchintelligence"
)

var (
	updateScorecardRuleID          string
	updateScorecardRuleName        string
	updateScorecardRuleDescription string
	updateScorecardRuleEnabled     bool
)

var CmdScorecardsUpdateScorecardRule = &cobra.Command{
	Use:   "update-scorecard-rule",
	Short: "Update an existing scorecard rule entity",
	Long:  "Update an existing scorecard rule entity via the New Relic Entity Management API.",
	Example: `# Update a scorecard rule entity by ID
newrelic scorecards update-scorecard-rule --id <scorecardRuleID> --name my-updated-rule

# Update a scorecard rule entity with a description
newrelic scorecards update-scorecard-rule --id <scorecardRuleID> --description "Updated description" --enabled`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicearchintelligence.EntityManagementScorecardRuleEntityUpdateInput{
			Name:        updateScorecardRuleName,
			Description: updateScorecardRuleDescription,
			Enabled:     updateScorecardRuleEnabled,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateScorecardRuleWithContext(utils.SignalCtx, updateScorecardRuleID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsUpdateScorecardRule)
	CmdScorecardsUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleID, "id", "", "ID of the scorecard rule entity to update")
	CmdScorecardsUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleName, "name", "", "Name of the scorecard rule entity")
	CmdScorecardsUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleDescription, "description", "", "Description of the scorecard rule entity")
	CmdScorecardsUpdateScorecardRule.Flags().BoolVar(&updateScorecardRuleEnabled, "enabled", false, "Whether the scorecard rule is enabled")
	utils.LogIfError(CmdScorecardsUpdateScorecardRule.MarkFlagRequired("id"))
}
