package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/logconfigurations"
)

var (
	updateDataPartitionAccountID  int
	updateDataPartitionID         string
	updateDataPartitionDescription string
	updateDataPartitionEnabled    bool
	updateDataPartitionNRQL       string
	updateDataPartitionAttrName   string
	updateDataPartitionAttrExpr   string
	updateDataPartitionAttrMethod string
	updateUseMatchingCriteria     bool
)

var CmdUpdateDataPartitionRule = &cobra.Command{
	Use:   "update-data-partition-rule",
	Short: "Update an existing log data partition rule",
	Long:  "Update an existing log data partition rule for the specified New Relic account.",
	Example: `newrelic logconfigurations update-data-partition-rule --accountId 12345 --id "abc123" --enabled true
newrelic logconfigurations update-data-partition-rule --accountId 12345 --id "abc123" --enabled true --description "Updated partition"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := logconfigurations.LogConfigurationsUpdateDataPartitionRuleInput{
			ID:          updateDataPartitionID,
			Description: updateDataPartitionDescription,
			Enabled:     updateDataPartitionEnabled,
			NRQL:        logconfigurations.NRQL(updateDataPartitionNRQL),
		}

		if updateUseMatchingCriteria {
			input.MatchingCriteria = &logconfigurations.LogConfigurationsDataPartitionRuleMatchingCriteriaInput{
				AttributeName:      updateDataPartitionAttrName,
				MatchingExpression: updateDataPartitionAttrExpr,
				MatchingMethod:     logconfigurations.LogConfigurationsDataPartitionRuleMatchingOperator(updateDataPartitionAttrMethod),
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

	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionDescription, "description", "", "A description of the data partition rule")
	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionNRQL, "nrql", "", "The NRQL query for the data partition rule")

	CmdUpdateDataPartitionRule.Flags().BoolVar(&updateUseMatchingCriteria, "useMatchingCriteria", false, "Whether to specify matching criteria for the rule")
	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionAttrName, "attributeName", "", "The attribute name for matching criteria")
	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionAttrExpr, "matchingExpression", "", "The matching expression for matching criteria")
	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionAttrMethod, "matchingMethod", "", "The matching method for matching criteria (e.g. LIKE, EQUALS)")
}
