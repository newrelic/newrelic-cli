package pathpoint

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/pathpoint"
)

var (
	getAccountID int
	getGUID      string
)

var CmdPathPointGetFlow = &cobra.Command{
	Use:   "get-flow",
	Short: "Get pathpoint",
	Long:  `Get pathpoint via the New Relic API.`,
	Example: `# Get pathpoint
newrelic pathpoint get

# Get with --accountId
newrelic pathpoint get --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.PathPoint.GetFlowWithContext(utils.SignalCtx, getAccountID, pathpoint.EntityGUID(getGUID))
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdPathPointGetFlow)
	CmdPathPointGetFlow.Flags().IntVar(&getAccountID, "accountId", 0, "accountId")
	CmdPathPointGetFlow.Flags().StringVar(&getGUID, "guid", "", "guid")
	utils.LogIfError(CmdPathPointGetFlow.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdPathPointGetFlow.MarkFlagRequired("guid"))
}
