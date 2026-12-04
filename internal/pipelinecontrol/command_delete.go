package pipelinecontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	deleteID string
)

var CmdPipelinecontrolDelete = &cobra.Command{
	Use:   "delete",
	Short: "Delete a pipeline control entity",
	Long:  `Delete a pipeline control entity via the New Relic API.`,
	Example: `# Delete a pipeline control entity by ID
newrelic pipelinecontrol delete --id value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Pipelinecontrol.EntityManagementDeleteWithContext(utils.SignalCtx, deleteID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdPipelinecontrolDelete)
	CmdPipelinecontrolDelete.Flags().StringVar(&deleteID, "id", "", "id")
	utils.LogIfError(CmdPipelinecontrolDelete.MarkFlagRequired("id"))
}
