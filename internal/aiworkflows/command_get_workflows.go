package aiworkflows

import (
	"encoding/json"

	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/ai"
)

var (
	getWorkflowsAccountID   int
	getWorkflowsCursor      string
	getWorkflowsFiltersJSON string
)

var CmdWorkflowsGet = &cobra.Command{
	Use:   "get-workflows",
	Short: "Get New Relic AI workflows",
	Long:  "Retrieve New Relic AI workflows for the specified account.",
	Example: `newrelic aiworkflows get-workflows --accountId 12345
newrelic aiworkflows get-workflows --accountId 12345 --cursor "some-cursor" --filters '{}'`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		var filters ai.AiWorkflowsFilters
		if getWorkflowsFiltersJSON != "" {
			utils.LogIfFatal(json.Unmarshal([]byte(getWorkflowsFiltersJSON), &filters))
		}

		result, err := client.NRClient.Workflows.GetWorkflowsWithContext(utils.SignalCtx, getWorkflowsAccountID, getWorkflowsCursor, filters)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdWorkflowsGet)

	CmdWorkflowsGet.Flags().IntVar(&getWorkflowsAccountID, "accountId", 0, "The account ID to retrieve workflows for")
	utils.LogIfError(CmdWorkflowsGet.MarkFlagRequired("accountId"))

	CmdWorkflowsGet.Flags().StringVar(&getWorkflowsCursor, "cursor", "", "Cursor for pagination")

	CmdWorkflowsGet.Flags().StringVar(&getWorkflowsFiltersJSON, "filters", "", "JSON object of filters to apply when retrieving workflows")
}
