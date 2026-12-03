package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateScorecardRuleID     string
	updateScorecardRuleName   string
	updateScorecardRuleDomain string
	updateScorecardRuleType   string
)

var CmdUpdateScorecardRule = &cobra.Command{
	Use:   "update-scorecard-rule",
	Short: "Update an existing scorecard rule entity",
	Long:  "Update an existing scorecard rule entity via the New Relic Scorecards API.",
	Example: `# Update a scorecard rule entity
newrelic scorecards update-scorecard-rule --id <scorecardRuleID> --name my-rule

# Update a scorecard rule entity with domain and type
newrelic scorecards update-scorecard-rule --id <scorecardRuleID> --name my-rule --domain MY_DOMAIN --type MY_TYPE`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementScorecardRuleEntityUpdateInput{
			Name:   updateScorecardRuleName,
			Domain: updateScorecardRuleDomain,
			Type:   updateScorecardRuleType,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateScorecardRuleWithContext(utils.SignalCtx, updateScorecardRuleID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateScorecardRule)
	CmdUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleID, "id", "", "ID of the scorecard rule entity to update")
	CmdUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleName, "name", "", "Name of the scorecard rule entity")
	CmdUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleDomain, "domain", "", "Domain of the scorecard rule entity")
	CmdUpdateScorecardRule.Flags().StringVar(&updateScorecardRuleType, "type", "", "Type of the scorecard rule entity")
	utils.LogIfError(CmdUpdateScorecardRule.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateScorecardRule.MarkFlagRequired("name"))
}
