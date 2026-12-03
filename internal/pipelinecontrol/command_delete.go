package pipelinecontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	deleteID string
	delete// int
)

var CmdPipelinecontrolDelete = &cobra.Command{
	Use:   "delete",
	Short: "Delete pipelinecontrol",
	Long: `Delete pipelinecontrol via the New Relic API.`,
	Example: `# Delete pipelinecontrol
newrelic pipelinecontrol delete

# Delete with --id
newrelic pipelinecontrol delete --id value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Pipelinecontrol.EntityManagementDeleteWithContext(utils.SignalCtx, deleteID, delete//)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdPipelinecontrolDelete)
	CmdPipelinecontrolDelete.Flags().StringVar(&deleteID, "id", "", "id")
	CmdPipelinecontrolDelete.Flags().IntVar(&delete//, "//", 0, "//")
	utils.LogIfError(CmdPipelinecontrolDelete.MarkFlagRequired("id"))
	utils.LogIfError(CmdPipelinecontrolDelete.MarkFlagRequired("//"))
}
