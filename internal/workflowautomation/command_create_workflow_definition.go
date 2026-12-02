package workflowautomation

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/workflowautomation"
)

var (
	createYaml      string
	createScopeID   string
	createScopeType string
	createTagKey    string
	createTagValues []string
)

var CmdCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a new workflow automation workflow definition",
	Long:    "Create a new workflow automation workflow definition using the provided YAML, scope, and tags.",
	Example: "newrelic workflowautomation create --yaml '<workflow yaml>' --id <scope-id> --type ACCOUNT --key env --values production staging",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		definition := workflowautomation.WorkflowAutomationCreateWorkflowDefinitionInput{
			Yaml: workflowautomation.SecureValue(createYaml),
		}
		scope := workflowautomation.WorkflowAutomationScopeInput{
			ID:   createScopeID,
			Type: workflowautomation.WorkflowAutomationScopeType(createScopeType),
		}
		tags := []workflowautomation.WorkflowAutomationTag{
			{
				Key:    createTagKey,
				Values: createTagValues,
			},
		}
		result, err := client.NRClient.WorkflowAutomation.WorkflowAutomationCreateWorkflowDefinitionWithContext(utils.SignalCtx, definition, scope, tags)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreate)
	CmdCreate.Flags().StringVar(&createYaml, "yaml", "", "YAML content of the workflow definition")
	CmdCreate.Flags().StringVar(&createScopeID, "id", "", "Scope ID for the workflow definition")
	CmdCreate.Flags().StringVar(&createScopeType, "type", "", "Scope type for the workflow definition")
	CmdCreate.Flags().StringVar(&createTagKey, "key", "", "Tag key for the workflow definition")
	CmdCreate.Flags().StringSliceVar(&createTagValues, "values", []string{}, "Tag values for the workflow definition")
	utils.LogIfError(CmdCreate.MarkFlagRequired("yaml"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("id"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("key"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("values"))
}
