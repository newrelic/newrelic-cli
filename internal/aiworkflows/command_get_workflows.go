package aiworkflows

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/ai"
)

var (
	getWorkflowsAccountID int
	getWorkflowsCursor    string
)

var CmdGetWorkflows = &cobra.Command{
	Use:   "get-workflows",
	Short: "Get New Relic AI workflows",
	Long:  "Get New Relic AI workflows for the specified account.",
	Example: `newrelic aiworkflows get-workflows --accountId 12345
newrelic aiworkflows get-workflows --accountId 12345 --cursor some-cursor-value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		filters := ai.AiWorkflowsFilters{}
		result, err := client.NRClient.Workflows.GetWorkflowsWithContext(utils.SignalCtx, getWorkflowsAccountID, getWorkflowsCursor, filters)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetWorkflows)

	CmdGetWorkflows.Flags().IntVar(&getWorkflowsAccountID, "accountId", 0, "The account ID to retrieve workflows for")
	CmdGetWorkflows.Flags().StringVar(&getWorkflowsCursor, "cursor", "", "The cursor for paginating through workflows")

	utils.LogIfError(CmdGetWorkflows.MarkFlagRequired("accountId"))
}
