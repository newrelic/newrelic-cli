package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/logconfigurations"
)

var (
	updateParsingRuleAccountID   int
	updateParsingRuleID          string
	updateParsingRuleAttribute   string
	updateParsingRuleDescription string
	updateParsingRuleEnabled     bool
	updateParsingRuleGrok        string
	updateParsingRuleLucene      string
	updateParsingRuleNRQL        string
)

var CmdUpdateParsingRule = &cobra.Command{
	Use:   "update-parsing-rule",
	Short: "Update an existing log parsing rule",
	Long:  "Update an existing log parsing rule for the specified New Relic account.",
	Example: `newrelic logconfigurations update-parsing-rule --accountId 12345 --id abc123 --description "My parsing rule" --enabled true --grok "%{COMMONAPACHELOG}" --lucene "logtype:apache" --nrql "SELECT * FROM Log WHERE logtype = 'apache'"
  newrelic logconfigurations update-parsing-rule --accountId 12345 --id abc123 --description "My parsing rule" --enabled true --grok "%{COMMONAPACHELOG}" --lucene "logtype:apache" --nrql "SELECT * FROM Log WHERE logtype = 'apache'" --attribute "message"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := logconfigurations.LogConfigurationsParsingRuleConfiguration{
			Attribute:   updateParsingRuleAttribute,
			Description: updateParsingRuleDescription,
			Enabled:     updateParsingRuleEnabled,
			Grok:        updateParsingRuleGrok,
			Lucene:      updateParsingRuleLucene,
			NRQL:        logconfigurations.NRQL(updateParsingRuleNRQL),
		}

		result, err := client.NRClient.Logconfigurations.LogConfigurationsUpdateParsingRuleWithContext(utils.SignalCtx, updateParsingRuleAccountID, updateParsingRuleID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateParsingRule)

	CmdUpdateParsingRule.Flags().IntVar(&updateParsingRuleAccountID, "accountId", 0, "The account ID for the parsing rule")
	utils.LogIfError(CmdUpdateParsingRule.MarkFlagRequired("accountId"))

	CmdUpdateParsingRule.Flags().StringVar(&updateParsingRuleID, "id", "", "The ID of the parsing rule to update")
	utils.LogIfError(CmdUpdateParsingRule.MarkFlagRequired("id"))

	CmdUpdateParsingRule.Flags().StringVar(&updateParsingRuleDescription, "description", "", "A description of the parsing rule")
	utils.LogIfError(CmdUpdateParsingRule.MarkFlagRequired("description"))

	CmdUpdateParsingRule.Flags().BoolVar(&updateParsingRuleEnabled, "enabled", false, "Whether the parsing rule is enabled")
	utils.LogIfError(CmdUpdateParsingRule.MarkFlagRequired("enabled"))

	CmdUpdateParsingRule.Flags().StringVar(&updateParsingRuleGrok, "grok", "", "The Grok pattern for the parsing rule")
	utils.LogIfError(CmdUpdateParsingRule.MarkFlagRequired("grok"))

	CmdUpdateParsingRule.Flags().StringVar(&updateParsingRuleLucene, "lucene", "", "The Lucene query for the parsing rule")
	utils.LogIfError(CmdUpdateParsingRule.MarkFlagRequired("lucene"))

	CmdUpdateParsingRule.Flags().StringVar(&updateParsingRuleNRQL, "nrql", "", "The NRQL query for the parsing rule")
	utils.LogIfError(CmdUpdateParsingRule.MarkFlagRequired("nrql"))

	CmdUpdateParsingRule.Flags().StringVar(&updateParsingRuleAttribute, "attribute", "", "The attribute for the parsing rule (optional)")
}
