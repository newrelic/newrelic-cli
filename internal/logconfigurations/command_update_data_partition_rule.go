package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/logconfigurations"
)

var (
	updateDataPartitionAccountID   int
	updateDataPartitionID          string
	updateDataPartitionDescription string
	updateDataPartitionEnabled     bool
	updateDataPartitionNRQL        string

	// matchingCriteria sub-fields
	updateDataPartitionAttrName    string
	updateDataPartitionMatchExpr   string
	updateDataPartitionMatchMethod string
	updateDataPartitionUseMatching bool
)

var CmdUpdateDataPartitionRule = &cobra.Command{
	Use:     "update-data-partition-rule",
	Short:   "Update a New Relic log data partition rule",
	Long:    "Update a New Relic log data partition rule for the specified account.",
	Example: `newrelic logconfigurations update-data-partition-rule --accountId 12345 --id abc123 --enabled true`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := logconfigurations.LogConfigurationsUpdateDataPartitionRuleInput{
			ID:          updateDataPartitionID,
			Description: updateDataPartitionDescription,
			Enabled:     updateDataPartitionEnabled,
			NRQL:        logconfigurations.NRQL(updateDataPartitionNRQL),
		}

		if updateDataPartitionUseMatching {
			input.MatchingCriteria = &logconfigurations.LogConfigurationsDataPartitionRuleMatchingCriteriaInput{
				AttributeName:      updateDataPartitionAttrName,
				MatchingExpression: updateDataPartitionMatchExpr,
				MatchingMethod:     logconfigurations.LogConfigurationsDataPartitionRuleMatchingOperator(updateDataPartitionMatchMethod),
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

	CmdUpdateDataPartitionRule.Flags().BoolVar(&updateDataPartitionUseMatching, "useMatchingCriteria", false, "Whether to supply matching criteria for the data partition rule")
	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionAttrName, "attributeName", "", "The attribute name for the matching criteria")
	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionMatchExpr, "matchingExpression", "", "The matching expression for the matching criteria")
	CmdUpdateDataPartitionRule.Flags().StringVar(&updateDataPartitionMatchMethod, "matchingMethod", "", "The matching method/operator for the matching criteria")
}
