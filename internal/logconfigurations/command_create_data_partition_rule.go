package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/logconfigurations"
)

var (
	createDataPartitionAccountID           int
	createDataPartitionDescription         string
	createDataPartitionEnabled             bool
	createDataPartitionNRQL                string
	createDataPartitionRetentionPolicy     string
	createDataPartitionTargetDataPartition string

	createDataPartitionAttributeName       string
	createDataPartitionMatchingExpression  string
	createDataPartitionMatchingMethod      string
	createDataPartitionUseMatchingCriteria bool
)

var CmdCreateDataPartitionRule = &cobra.Command{
	Use:   "create-data-partition-rule",
	Short: "Create a new log data partition rule",
	Long:  "Create a new log data partition rule for the specified New Relic account.",
	Example: `newrelic logconfigurations create-data-partition-rule --accountId 12345 --enabled true --retentionPolicy STANDARD --targetDataPartition Log_myPartition
  newrelic logconfigurations create-data-partition-rule --accountId 12345 --enabled true --retentionPolicy STANDARD --targetDataPartition Log_myPartition --description "My partition" --nrql "SELECT * FROM Log"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := logconfigurations.LogConfigurationsCreateDataPartitionRuleInput{
			Description:         createDataPartitionDescription,
			Enabled:             createDataPartitionEnabled,
			NRQL:                logconfigurations.NRQL(createDataPartitionNRQL),
			RetentionPolicy:     logconfigurations.LogConfigurationsDataPartitionRuleRetentionPolicyType(createDataPartitionRetentionPolicy),
			TargetDataPartition: logconfigurations.LogConfigurationsLogDataPartitionName(createDataPartitionTargetDataPartition),
		}

		if createDataPartitionUseMatchingCriteria {
			input.MatchingCriteria = &logconfigurations.LogConfigurationsDataPartitionRuleMatchingCriteriaInput{
				AttributeName:      createDataPartitionAttributeName,
				MatchingExpression: createDataPartitionMatchingExpression,
				MatchingMethod:     logconfigurations.LogConfigurationsDataPartitionRuleMatchingOperator(createDataPartitionMatchingMethod),
			}
		}

		result, err := client.NRClient.Logconfigurations.LogConfigurationsCreateDataPartitionRuleWithContext(utils.SignalCtx, createDataPartitionAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateDataPartitionRule)

	CmdCreateDataPartitionRule.Flags().IntVar(&createDataPartitionAccountID, "accountId", 0, "The account ID for the data partition rule")
	utils.LogIfError(CmdCreateDataPartitionRule.MarkFlagRequired("accountId"))

	CmdCreateDataPartitionRule.Flags().BoolVar(&createDataPartitionEnabled, "enabled", false, "Whether the data partition rule is enabled")
	utils.LogIfError(CmdCreateDataPartitionRule.MarkFlagRequired("enabled"))

	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionRetentionPolicy, "retentionPolicy", "", "The retention policy for the data partition (e.g. STANDARD, SECONDARY)")
	utils.LogIfError(CmdCreateDataPartitionRule.MarkFlagRequired("retentionPolicy"))

	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionTargetDataPartition, "targetDataPartition", "", "The name of the target data partition (e.g. Log_myPartition)")
	utils.LogIfError(CmdCreateDataPartitionRule.MarkFlagRequired("targetDataPartition"))

	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionDescription, "description", "", "A description of the data partition rule")
	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionNRQL, "nrql", "", "The NRQL query for the data partition rule")

	CmdCreateDataPartitionRule.Flags().BoolVar(&createDataPartitionUseMatchingCriteria, "useMatchingCriteria", false, "Whether to use matching criteria for the data partition rule")
	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionAttributeName, "attributeName", "", "The attribute name for matching criteria (required if useMatchingCriteria is set)")
	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionMatchingExpression, "matchingExpression", "", "The matching expression for matching criteria (required if useMatchingCriteria is set)")
	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionMatchingMethod, "matchingMethod", "", "The matching method/operator for matching criteria (required if useMatchingCriteria is set)")
}
