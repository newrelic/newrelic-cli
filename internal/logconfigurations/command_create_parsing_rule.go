package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/logconfigurations"
)

var (
	createParsingRuleAccountID   int
	createParsingRuleAttribute   string
	createParsingRuleDescription string
	createParsingRuleEnabled     bool
	createParsingRuleGrok        string
	createParsingRuleLucene      string
	createParsingRuleNRQL        string
)

var CmdCreateParsingRule = &cobra.Command{
	Use:   "create-parsing-rule",
	Short: "Create a new log parsing rule",
	Long:  "Create a new log parsing rule for the specified New Relic account.",
	Example: `newrelic logconfigurations create-parsing-rule --accountId 12345 --description "My parsing rule" --enabled true --grok "%{COMMONAPACHELOG}" --lucene "logtype:apache" --nrql "SELECT * FROM Log WHERE logtype = 'apache'"
  newrelic logconfigurations create-parsing-rule --accountId 12345 --description "My parsing rule" --enabled true --grok "%{COMMONAPACHELOG}" --lucene "logtype:apache" --nrql "SELECT * FROM Log WHERE logtype = 'apache'" --attribute "message"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := logconfigurations.LogConfigurationsParsingRuleConfiguration{
			Attribute:   createParsingRuleAttribute,
			Description: createParsingRuleDescription,
			Enabled:     createParsingRuleEnabled,
			Grok:        createParsingRuleGrok,
			Lucene:      createParsingRuleLucene,
			NRQL:        logconfigurations.NRQL(createParsingRuleNRQL),
		}

		result, err := client.NRClient.Logconfigurations.LogConfigurationsCreateParsingRuleWithContext(utils.SignalCtx, createParsingRuleAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateParsingRule)

	CmdCreateParsingRule.Flags().IntVar(&createParsingRuleAccountID, "accountId", 0, "The account ID for the parsing rule")
	utils.LogIfError(CmdCreateParsingRule.MarkFlagRequired("accountId"))

	CmdCreateParsingRule.Flags().StringVar(&createParsingRuleDescription, "description", "", "A description of the parsing rule")
	utils.LogIfError(CmdCreateParsingRule.MarkFlagRequired("description"))

	CmdCreateParsingRule.Flags().BoolVar(&createParsingRuleEnabled, "enabled", false, "Whether the parsing rule is enabled")
	utils.LogIfError(CmdCreateParsingRule.MarkFlagRequired("enabled"))

	CmdCreateParsingRule.Flags().StringVar(&createParsingRuleGrok, "grok", "", "The Grok pattern for the parsing rule")
	utils.LogIfError(CmdCreateParsingRule.MarkFlagRequired("grok"))

	CmdCreateParsingRule.Flags().StringVar(&createParsingRuleLucene, "lucene", "", "The Lucene query for the parsing rule")
	utils.LogIfError(CmdCreateParsingRule.MarkFlagRequired("lucene"))

	CmdCreateParsingRule.Flags().StringVar(&createParsingRuleNRQL, "nrql", "", "The NRQL query for the parsing rule")
	utils.LogIfError(CmdCreateParsingRule.MarkFlagRequired("nrql"))

	CmdCreateParsingRule.Flags().StringVar(&createParsingRuleAttribute, "attribute", "", "The attribute for the parsing rule (optional)")
}
