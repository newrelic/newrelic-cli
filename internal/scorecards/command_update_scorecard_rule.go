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

var CmdUpdateScorecardRule = &cobra.Command{
	Use:   "update-scorecard-rule",
	Short: "Update an existing scorecard rule entity",
	Long:  "Update an existing scorecard rule entity via the New Relic Scorecards API.",
	Example: `# Update a scorecard rule entity
newrelic scorecards update-scorecard-rule --id <rule-id> --name my-updated-rule

# Update a scorecard rule entity with a description
newrelic scorecards update-scorecard-rule --id <rule-id> --name my-updated-rule --description "Updated description"`,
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
	Command.AddCommand(CmdUpdateScorecardRule)
	CmdUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleID, "id", "", "ID of the scorecard rule entity to update")
	CmdUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleName, "name", "", "New name for the scorecard rule entity")
	CmdUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleDescription, "description", "", "New description for the scorecard rule entity")
	CmdUpdateScorecardRule.Flags().BoolVar(&updateScorecardRuleEnabled, "enabled", false, "Whether the scorecard rule is enabled")
	utils.LogIfError(CmdUpdateScorecardRule.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateScorecardRule.MarkFlagRequired("name"))
}
