package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/logconfigurations"
)

var (
	updateDataPartitionAccountID           int
	updateDataPartitionID                  string
	updateDataPartitionDescription         string
	updateDataPartitionEnabled             bool
	updateDataPartitionNRQL                string
	updateDataPartitionRetentionPolicy     string
	updateDataPartitionTargetDataPartition string

	updateDataPartitionAttributeName       string
	updateDataPartitionMatchingExpression  string
	updateDataPartitionMatchingMethod      string
	updateDataPartitionUseMatchingCriteria bool
)

var CmdUpdateDataPartitionRule = &cobra.Command{
	Use:   "update-data-partition-rule",
	Short: "Update an existing log data partition rule",
	Long:  "Update an existing log data partition rule for the specified New Relic account.",
	Example: `newrelic logconfigurations update-data-partition-rule --accountId 12345 --id abc123 --enabled true --retentionPolicy STANDARD --targetDataPartition Log_myPartition`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := logconfigurations.LogConfigurationsUpdateDataPartitionRuleInput{
			ID:                  updateDataPartitionID,
			Description:         updateDataPartitionDescription,
			Enabled:             updateDataPartitionEnabled,
			NRQL:                logconfigurations.NRQL(updateDataPartitionNRQL),
			RetentionPolicy:     logconfigurations.LogConfigurationsDataPartitionRuleRetentionPolicyType(updateDataPartitionRetentionPolicy),
			TargetDataPartition: logconfigurations.LogConfigurationsLogDataPartitionName(updateDataPartitionTargetDataPartition),
		}

		if updateDataPartitionUseMatchingCriteria {
			input.MatchingCriteria = &logconfigurations.LogConfigurationsDataPartitionRuleMatchingCriteriaInput{
				AttributeName:      updateDataPartitionAttributeName,
				MatchingExpression: updateDataPartitionMatchingExpression,
				MatchingMethod:     logconfigurations.LogConfigurationsDataPartitionRuleMatchingOperator(updateDataPartitionMatchingMethod),
			}
		}

		result, err := client.NRClient.Logconfigurations.LogConfigurationsUpdateDataPartitionRuleWithContext(utils.SignalCtx, updateDataPartitionAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateDataPartitionRule)

	CmdUpdateDataPartitionRule.Flags().IntVar(&updateDataPartitionAccountID, "accountId", 0, "The account ID for the data partition rule")
	utils.LogIfError(CmdUpdateDataPartitionRule.MarkFlagRequired("accountId"))

	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionID, "id", "", "The ID of the data partition rule to update")
	utils.LogIfError(CmdUpdateDataPartitionRule.MarkFlagRequired("id"))

	CmdUpdateDataPartitionRule.Flags().BoolVar(&updateDataPartitionEnabled, "enabled", false, "Whether the data partition rule is enabled")
	utils.LogIfError(CmdUpdateDataPartitionRule.MarkFlagRequired("enabled"))

	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionRetentionPolicy, "retentionPolicy", "", "The retention policy for the data partition (e.g. STANDARD, SECONDARY)")
	utils.LogIfError(CmdUpdateDataPartitionRule.MarkFlagRequired("retentionPolicy"))

	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionTargetDataPartition, "targetDataPartition", "", "The name of the target data partition (e.g. Log_myPartition)")
	utils.LogIfError(CmdUpdateDataPartitionRule.MarkFlagRequired("targetDataPartition"))

	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionDescription, "description", "", "A description of the data partition rule")
	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionNRQL, "nrql", "", "The NRQL query for the data partition rule")

	CmdUpdateDataPartitionRule.Flags().BoolVar(&updateDataPartitionUseMatchingCriteria, "useMatchingCriteria", false, "Whether to specify matching criteria for the data partition rule")
	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionAttributeName, "attributeName", "", "The attribute name for matching criteria (required if useMatchingCriteria is set)")
	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionMatchingExpression, "matchingExpression", "", "The matching expression for matching criteria (required if useMatchingCriteria is set)")
	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionMatchingMethod, "matchingMethod", "", "The matching method/operator for matching criteria (required if useMatchingCriteria is set)")
}
