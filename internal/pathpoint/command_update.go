package pathpoint

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/pathpoint"
)

var (
	updateGUID        string
	updateName        string
	updateCategory    string
	updateDescription string
)

var CmdPathPointUpdate = &cobra.Command{
	Use:   "update",
	Short: "Update an existing PathPoint flow",
	Long:  "Update an existing PathPoint flow identified by its GUID with the specified attributes.",
	Example: `newrelic pathpoint update --guid <GUID> --name my-updated-flow
newrelic pathpoint update --guid <GUID> --name my-flow --category my-category --description "my description"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		flowUpdateInput := pathpoint.PathPointFlowUpdateInput{
			Name:        updateName,
			Category:    updateCategory,
			Description: updateDescription,
		}
		result, err := client.NRClient.PathPoint.PathPointUpdateWithContext(utils.SignalCtx, pathpoint.EntityGUID(updateGUID), flowUpdateInput)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdPathPointUpdate)

	CmdPathPointUpdate.Flags().StringVar(&updateGUID, "guid", "", "GUID of the PathPoint flow to update")
	CmdPathPointUpdate.Flags().StringVar(&updateName, "name", "", "Name of the PathPoint flow")
	CmdPathPointUpdate.Flags().StringVar(&updateCategory, "category", "", "Category of the PathPoint flow")
	CmdPathPointUpdate.Flags().StringVar(&updateDescription, "description", "", "Description of the PathPoint flow")

	utils.LogIfError(CmdPathPointUpdate.MarkFlagRequired("guid"))
	utils.LogIfError(CmdPathPointUpdate.MarkFlagRequired("name"))
}
