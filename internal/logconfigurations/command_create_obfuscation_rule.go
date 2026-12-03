package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/logconfigurations"
)

var (
	createObfuscationRuleAccountID   int
	createObfuscationRuleDescription string
	createObfuscationRuleEnabled     bool
	createObfuscationRuleFilter      string
	createObfuscationRuleName        string
)

var CmdCreateObfuscationRule = &cobra.Command{
	Use:   "create-obfuscation-rule",
	Short: "Create a new log obfuscation rule",
	Long:  "Create a new log obfuscation rule for the specified New Relic account.",
	Example: `newrelic logconfigurations create-obfuscation-rule --accountId 12345 --name "My Rule" --filter "SELECT * FROM Log" --enabled true
newrelic logconfigurations create-obfuscation-rule --accountId 12345 --name "My Rule" --filter "SELECT * FROM Log" --enabled true --description "Obfuscate sensitive data"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := logconfigurations.LogConfigurationsCreateObfuscationRuleInput{
			Description: createObfuscationRuleDescription,
			Enabled:     createObfuscationRuleEnabled,
			Filter:      logconfigurations.NRQL(createObfuscationRuleFilter),
			Name:        createObfuscationRuleName,
		}

		result, err := client.NRClient.Logconfigurations.LogConfigurationsCreateObfuscationRuleWithContext(utils.SignalCtx, createObfuscationRuleAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateObfuscationRule)

	CmdCreateObfuscationRule.Flags().IntVar(&createObfuscationRuleAccountID, "accountId", 0, "The account ID for the obfuscation rule")
	utils.LogIfError(CmdCreateObfuscationRule.MarkFlagRequired("accountId"))

	CmdCreateObfuscationRule.Flags().StringVar(&createObfuscationRuleName, "name", "", "The name of the obfuscation rule")
	utils.LogIfError(CmdCreateObfuscationRule.MarkFlagRequired("name"))

	CmdCreateObfuscationRule.Flags().StringVar(&createObfuscationRuleFilter, "filter", "", "The NRQL filter for the obfuscation rule")
	utils.LogIfError(CmdCreateObfuscationRule.MarkFlagRequired("filter"))

	CmdCreateObfuscationRule.Flags().BoolVar(&createObfuscationRuleEnabled, "enabled", false, "Whether the obfuscation rule is enabled")
	utils.LogIfError(CmdCreateObfuscationRule.MarkFlagRequired("enabled"))

	CmdCreateObfuscationRule.Flags().StringVar(&createObfuscationRuleDescription, "description", "", "A description of the obfuscation rule")
}
