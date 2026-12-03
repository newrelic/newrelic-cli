package pipelinecontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"
	"github.com/newrelic/newrelic-client-go/v2/pkg/pipelinecontrol"
)

var (
	updateCloudRuleID          string
	updateCloudRuleVersion     int
	updateCloudRuleDescription string
	updateCloudRuleNRQL        string
	updateCloudRuleName        string
)

var CmdUpdatePipelineCloudRule = &cobra.Command{
	Use:   "update-pipeline-cloud-rule",
	Short: "Update an existing pipeline cloud rule entity",
	Long:  "Update an existing pipeline cloud rule entity in New Relic entity management.",
	Example: `newrelic pipelinecontrol update-pipeline-cloud-rule --id <entityID> --version 1 --description "Updated rule"
newrelic pipelinecontrol update-pipeline-cloud-rule --id <entityID> --version 1 --description "Updated rule" --nrql "SELECT * FROM Log" --name my-rule`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := pipelinecontrol.EntityManagementPipelineCloudRuleEntityUpdateInput{
			Description: updateCloudRuleDescription,
			NRQL:        nrdb.NRQL(updateCloudRuleNRQL),
			Name:        updateCloudRuleName,
		}

		result, err := client.NRClient.Pipelinecontrol.EntityManagementUpdatePipelineCloudRuleWithContext(utils.SignalCtx, updateCloudRuleID, input, updateCloudRuleVersion)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdatePipelineCloudRule)

	CmdUpdatePipelineCloudRule.Flags().StringVar(&updateCloudRuleID, "id", "", "ID of the pipeline cloud rule entity to update")
	CmdUpdatePipelineCloudRule.Flags().IntVar(&updateCloudRuleVersion, "version", 0, "Version of the pipeline cloud rule entity")
	CmdUpdatePipelineCloudRule.Flags().StringVar(&updateCloudRuleDescription, "description", "", "Description of the pipeline cloud rule")
	CmdUpdatePipelineCloudRule.Flags().StringVar(&updateCloudRuleNRQL, "nrql", "", "NRQL query for the pipeline cloud rule")
	CmdUpdatePipelineCloudRule.Flags().StringVar(&updateCloudRuleName, "name", "", "Name of the pipeline cloud rule")

	utils.LogIfError(CmdUpdatePipelineCloudRule.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdatePipelineCloudRule.MarkFlagRequired("version"))
	utils.LogIfError(CmdUpdatePipelineCloudRule.MarkFlagRequired("description"))
}
