package pathpoint

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/pathpoint"
)

var (
	deleteGUID string
)

var CmdPathPointDelete = &cobra.Command{
	Use:   "delete",
	Short: "Delete pathpoint",
	Long:  `Delete pathpoint via the New Relic API.`,
	Example: `# Delete pathpoint
newrelic pathpoint delete

# Delete with --guid
newrelic pathpoint delete --guid value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.PathPoint.PathPointDeleteWithContext(utils.SignalCtx, pathpoint.EntityGUID(deleteGUID))
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdPathPointDelete)
	CmdPathPointDelete.Flags().StringVar(&deleteGUID, "guid", "", "guid")
	utils.LogIfError(CmdPathPointDelete.MarkFlagRequired("guid"))
}
