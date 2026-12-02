package workflowautomation

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/workflowautomation"
)

var (
	deleteName      string
	deleteScopeID   string
	deleteScopeType string
)

var CmdDelete = &cobra.Command{
	Use:     "delete",
	Short:   "Delete a workflow automation workflow definition",
	Long:    "Delete an existing workflow automation workflow definition by name within the specified scope.",
	Example: "newrelic workflowautomation delete --name my-workflow --id <scope-id> --type ACCOUNT",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		definition := workflowautomation.WorkflowAutomationDeleteWorkflowDefinitionInput{
			Name: deleteName,
		}
		scope := workflowautomation.WorkflowAutomationScopeInput{
			ID:   deleteScopeID,
			Type: workflowautomation.WorkflowAutomationScopeType(deleteScopeType),
		}
		result, err := client.NRClient.WorkflowAutomation.WorkflowAutomationDeleteWorkflowDefinitionWithContext(utils.SignalCtx, definition, scope)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDelete)
	CmdDelete.Flags().StringVar(&deleteName, "name", "", "Name of the workflow definition to delete")
	CmdDelete.Flags().StringVar(&deleteScopeID, "id", "", "Scope ID for the workflow definition")
	CmdDelete.Flags().StringVar(&deleteScopeType, "type", "", "Scope type for the workflow definition")
	utils.LogIfError(CmdDelete.MarkFlagRequired("name"))
	utils.LogIfError(CmdDelete.MarkFlagRequired("id"))
}
