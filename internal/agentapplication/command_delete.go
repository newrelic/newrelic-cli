package agentapplication

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/common"
)

var (
	deleteGUID string
)

var CmdAgentApplicationsDelete = &cobra.Command{
	Use:   "delete",
	Short: "Delete agentapplications",
	Long:  `Delete agentapplications via the New Relic API.`,
	Example: `# Delete agentapplications
newrelic agentapplication delete

# Delete with --guid
newrelic agentapplication delete --guid value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.AgentApplications.AgentApplicationDeleteWithContext(utils.SignalCtx, common.EntityGUID(deleteGUID))
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAgentApplicationsDelete)
	CmdAgentApplicationsDelete.Flags().StringVar(&deleteGUID, "guid", "", "guid")
	utils.LogIfError(CmdAgentApplicationsDelete.MarkFlagRequired("guid"))
}
