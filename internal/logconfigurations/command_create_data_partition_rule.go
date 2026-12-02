package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/logconfigurations"
)

var (
	createDataPartitionAccountID       int
	createDataPartitionDescription     string
	createDataPartitionEnabled         bool
	createDataPartitionNRQL            string
	createDataPartitionRetentionPolicy string
	createDataPartitionTarget          string

	// matchingCriteria sub-fields
	createDataPartitionAttrName    string
	createDataPartitionMatchExpr   string
	createDataPartitionMatchMethod string
	createDataPartitionUseMatching bool
)

var CmdCreateDataPartitionRule = &cobra.Command{
	Use:     "create-data-partition-rule",
	Short:   "Create a New Relic log data partition rule",
	Long:    "Create a New Relic log data partition rule for the specified account.",
	Example: `newrelic logconfigurations create-data-partition-rule --accountId 12345 --enabled true --retentionPolicy STANDARD --targetDataPartition Log_myPartition --nrql "SELECT * FROM Log"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := logconfigurations.LogConfigurationsCreateDataPartitionRuleInput{
			Description:         createDataPartitionDescription,
			Enabled:             createDataPartitionEnabled,
			NRQL:                logconfigurations.NRQL(createDataPartitionNRQL),
			RetentionPolicy:     logconfigurations.LogConfigurationsDataPartitionRuleRetentionPolicyType(createDataPartitionRetentionPolicy),
			TargetDataPartition: logconfigurations.LogConfigurationsLogDataPartitionName(createDataPartitionTarget),
		}

		if createDataPartitionUseMatching {
			input.MatchingCriteria = &logconfigurations.LogConfigurationsDataPartitionRuleMatchingCriteriaInput{
				AttributeName:      createDataPartitionAttrName,
				MatchingExpression: createDataPartitionMatchExpr,
				MatchingMethod:     logconfigurations.LogConfigurationsDataPartitionRuleMatchingOperator(createDataPartitionMatchMethod),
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

	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionRetentionPolicy, "retentionPolicy", "", "The retention policy type for the data partition rule (e.g. STANDARD, SECONDARY)")
	utils.LogIfError(CmdCreateDataPartitionRule.MarkFlagRequired("retentionPolicy"))

	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionTarget, "targetDataPartition", "", "The target data partition name (e.g. Log_myPartition)")
	utils.LogIfError(CmdCreateDataPartitionRule.MarkFlagRequired("targetDataPartition"))

	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionDescription, "description", "", "A description of the data partition rule")
	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionNRQL, "nrql", "", "The NRQL query for the data partition rule")

	CmdCreateDataPartitionRule.Flags().BoolVar(&createDataPartitionUseMatching, "useMatchingCriteria", false, "Whether to supply matching criteria for the data partition rule")
	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionAttrName, "attributeName", "", "The attribute name for the matching criteria")
	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionMatchExpr, "matchingExpression", "", "The matching expression for the matching criteria")
	CmdCreateDataPartitionRule.Flags().StringVar(&createDataPartitionMatchMethod, "matchingMethod", "", "The matching method/operator for the matching criteria")
}
