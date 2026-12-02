package workflowautomation

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/workflowautomation"
)

var (
	updateYaml      string
	updateScopeID   string
	updateScopeType string
	updateTagKey    string
	updateTagValues []string
)

var CmdUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update an existing workflow automation workflow definition",
	Long:    "Update an existing workflow automation workflow definition using the provided YAML, scope, and tags.",
	Example: "newrelic workflowautomation update --yaml '<workflow yaml>' --id <scope-id> --type ACCOUNT --key env --values production staging",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		definition := workflowautomation.WorkflowAutomationUpdateWorkflowDefinitionInput{
			Yaml: workflowautomation.SecureValue(updateYaml),
		}
		scope := workflowautomation.WorkflowAutomationScopeInput{
			ID:   updateScopeID,
			Type: workflowautomation.WorkflowAutomationScopeType(updateScopeType),
		}
		tags := []workflowautomation.WorkflowAutomationTag{
			{
				Key:    updateTagKey,
				Values: updateTagValues,
			},
		}
		result, err := client.NRClient.WorkflowAutomation.WorkflowAutomationUpdateWorkflowDefinitionWithContext(utils.SignalCtx, definition, scope, tags)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdate)
	CmdUpdate.Flags().StringVar(&updateYaml, "yaml", "", "YAML content of the workflow definition")
	CmdUpdate.Flags().StringVar(&updateScopeID, "id", "", "Scope ID for the workflow definition")
	CmdUpdate.Flags().StringVar(&updateScopeType, "type", "", "Scope type for the workflow definition")
	CmdUpdate.Flags().StringVar(&updateTagKey, "key", "", "Tag key for the workflow definition")
	CmdUpdate.Flags().StringSliceVar(&updateTagValues, "values", []string{}, "Tag values for the workflow definition")
	utils.LogIfError(CmdUpdate.MarkFlagRequired("yaml"))
	utils.LogIfError(CmdUpdate.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdate.MarkFlagRequired("key"))
	utils.LogIfError(CmdUpdate.MarkFlagRequired("values"))
}
