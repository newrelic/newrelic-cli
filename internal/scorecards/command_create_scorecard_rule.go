package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/servicearchintelligence"
)

var (
	createScorecardRuleName        string
	createScorecardRuleDescription string
	createScorecardRuleEnabled     bool
)

var CmdScorecardsCreateScorecardRule = &cobra.Command{
	Use:   "create-scorecard-rule",
	Short: "Create a new scorecard rule entity",
	Long:  "Create a new scorecard rule entity via the New Relic Entity Management API.",
	Example: `# Create a scorecard rule entity
newrelic scorecards create-scorecard-rule --name my-rule --enabled

# Create a scorecard rule entity with a description
newrelic scorecards create-scorecard-rule --name my-rule --description "My rule" --enabled`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicearchintelligence.EntityManagementScorecardRuleEntityCreateInput{
			Name:        createScorecardRuleName,
			Description: createScorecardRuleDescription,
			Enabled:     createScorecardRuleEnabled,
		}
		result, err := client.NRClient.Scorecards.EntityManagementCreateScorecardRuleWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsCreateScorecardRule)
	CmdScorecardsCreateScorecardRule.Flags().StringVar(&createScorecardRuleName, "name", "", "Name of the scorecard rule entity")
	CmdScorecardsCreateScorecardRule.Flags().StringVar(&createScorecardRuleDescription, "description", "", "Description of the scorecard rule entity")
	CmdScorecardsCreateScorecardRule.Flags().BoolVar(&createScorecardRuleEnabled, "enabled", false, "Whether the scorecard rule is enabled")
	utils.LogIfError(CmdScorecardsCreateScorecardRule.MarkFlagRequired("name"))
}
