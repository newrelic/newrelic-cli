package pipelinecontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/pipelinecontrol"
	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"
)

var (
	createCloudRuleDescription string
	createCloudRuleNRQL        string
	createCloudRuleName        string
	createCloudRuleScopeID     string
	createCloudRuleScopeType   string
)

var CmdCreatePipelineCloudRule = &cobra.Command{
	Use:   "create-pipeline-cloud-rule",
	Short: "Create a new pipeline cloud rule entity",
	Long:  "Create a new pipeline cloud rule entity in New Relic entity management.",
	Example: `newrelic pipelinecontrol create-pipeline-cloud-rule --name my-rule --nrql "SELECT * FROM Log"
newrelic pipelinecontrol create-pipeline-cloud-rule --name my-rule --nrql "SELECT * FROM Log" --description "My cloud rule" --scope-id 12345 --scope-type ACCOUNT`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := pipelinecontrol.EntityManagementPipelineCloudRuleEntityCreateInput{
			Description: createCloudRuleDescription,
			NRQL:        nrdb.NRQL(createCloudRuleNRQL),
			Name:        createCloudRuleName,
		}

		if createCloudRuleScopeID != "" || createCloudRuleScopeType != "" {
			input.Scope = pipelinecontrol.EntityManagementScopedReferenceInput{
				ID:   createCloudRuleScopeID,
				Type: pipelinecontrol.EntityManagementEntityScope(createCloudRuleScopeType),
			}
		}

		result, err := client.NRClient.Pipelinecontrol.EntityManagementCreatePipelineCloudRuleWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreatePipelineCloudRule)

	CmdCreatePipelineCloudRule.Flags().StringVar(&createCloudRuleName, "name", "", "Name of the pipeline cloud rule")
	CmdCreatePipelineCloudRule.Flags().StringVar(&createCloudRuleNRQL, "nrql", "", "NRQL query for the pipeline cloud rule")
	CmdCreatePipelineCloudRule.Flags().StringVar(&createCloudRuleDescription, "description", "", "Description of the pipeline cloud rule")
	CmdCreatePipelineCloudRule.Flags().StringVar(&createCloudRuleScopeID, "scope-id", "", "ID of the scope for the pipeline cloud rule")
	CmdCreatePipelineCloudRule.Flags().StringVar(&createCloudRuleScopeType, "scope-type", "", "Type of the scope for the pipeline cloud rule")

	utils.LogIfError(CmdCreatePipelineCloudRule.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreatePipelineCloudRule.MarkFlagRequired("nrql"))
}
