package pipelinecontrol

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	searchCursor string
	searchQuery  string
)

var CmdPipelinecontrolSearch = &cobra.Command{
	Use:   "search",
	Short: "Search pipelinecontrol",
	Long:  `Search pipelinecontrol via the New Relic API.`,
	Example: `# Search pipelinecontrol
newrelic pipelinecontrol search

# Search with --cursor
newrelic pipelinecontrol search --cursor value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Pipelinecontrol.GetEntitySearchWithContext(utils.SignalCtx, searchCursor, searchQuery)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdPipelinecontrolSearch)
	CmdPipelinecontrolSearch.Flags().StringVar(&searchCursor, "cursor", "", "cursor")
	CmdPipelinecontrolSearch.Flags().StringVar(&searchQuery, "query", "", "query")
	utils.LogIfError(CmdPipelinecontrolSearch.MarkFlagRequired("cursor"))
	utils.LogIfError(CmdPipelinecontrolSearch.MarkFlagRequired("query"))
}
