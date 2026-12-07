package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	createScorecardRuleName   string
	createScorecardRuleDomain string
	createScorecardRuleType   string
)

var CmdCreateScorecardRule = &cobra.Command{
	Use:   "create-scorecard-rule",
	Short: "Create a new scorecard rule entity",
	Long:  "Create a new scorecard rule entity via the New Relic Scorecards API.",
	Example: `# Create a scorecard rule entity
newrelic scorecards create-scorecard-rule --name my-rule

# Create a scorecard rule entity with domain and type
newrelic scorecards create-scorecard-rule --name my-rule --domain MY_DOMAIN --type MY_TYPE`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementScorecardRuleEntityCreateInput{
			Name:   createScorecardRuleName,
			Domain: createScorecardRuleDomain,
			Type:   createScorecardRuleType,
		}
		result, err := client.NRClient.Scorecards.EntityManagementCreateScorecardRuleWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateScorecardRule)
	CmdCreateScorecardRule.Flags().StringVar(&createScorecardRuleName, "name", "", "Name of the scorecard rule entity")
	CmdCreateScorecardRule.Flags().StringVar(&createScorecardRuleDomain, "domain", "", "Domain of the scorecard rule entity")
	CmdCreateScorecardRule.Flags().StringVar(&createScorecardRuleType, "type", "", "Type of the scorecard rule entity")
	utils.LogIfError(CmdCreateScorecardRule.MarkFlagRequired("name"))
}
