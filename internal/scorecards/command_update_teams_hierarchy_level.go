package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateTeamsHierarchyLevelID   string
	updateTeamsHierarchyLevelName string
)

var CmdUpdateTeamsHierarchyLevel = &cobra.Command{
	Use:   "update-teams-hierarchy-level",
	Short: "Update an existing teams hierarchy level entity",
	Long:  "Update an existing teams hierarchy level entity via the New Relic Scorecards API.",
	Example: `# Update a teams hierarchy level with a new name
newrelic scorecards update-teams-hierarchy-level --id abc-123 --name my-updated-hierarchy-level`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementTeamsHierarchyLevelEntityUpdateInput{
			Name: updateTeamsHierarchyLevelName,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateTeamsHierarchyLevelWithContext(utils.SignalCtx, updateTeamsHierarchyLevelID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateTeamsHierarchyLevel)
	CmdUpdateTeamsHierarchyLevel.Flags().StringVar(&updateTeamsHierarchyLevelID, "id", "", "ID of the teams hierarchy level entity to update")
	CmdUpdateTeamsHierarchyLevel.Flags().StringVar(&updateTeamsHierarchyLevelName, "name", "", "New name for the teams hierarchy level entity")
	utils.LogIfError(CmdUpdateTeamsHierarchyLevel.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateTeamsHierarchyLevel.MarkFlagRequired("name"))
}
