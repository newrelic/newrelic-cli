package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateTeamsHierarchyLevelID    string
	updateTeamsHierarchyLevelValue int
)

var CmdScorecardsUpdateTeamsHierarchyLevel = &cobra.Command{
	Use:   "update-teams-hierarchy-level",
	Short: "Update the teams hierarchy level entity",
	Long:  "Update the teams hierarchy level entity via the New Relic Scorecards API.",
	Example: `# Update a teams hierarchy level entity
newrelic scorecards update-teams-hierarchy-level --id <entityId> --hierarchyLevel 2

# Update a teams hierarchy level entity with a specific level
newrelic scorecards update-teams-hierarchy-level --id <entityId> --hierarchyLevel 3`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementTeamsHierarchyLevelEntityUpdateInput{
			HierarchyLevel: updateTeamsHierarchyLevelValue,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateTeamsHierarchyLevelWithContext(utils.SignalCtx, updateTeamsHierarchyLevelID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsUpdateTeamsHierarchyLevel)
	CmdScorecardsUpdateTeamsHierarchyLevel.Flags().StringVar(&updateTeamsHierarchyLevelID, "id", "", "ID of the teams hierarchy level entity to update")
	CmdScorecardsUpdateTeamsHierarchyLevel.Flags().IntVar(&updateTeamsHierarchyLevelValue, "hierarchyLevel", 0, "Hierarchy level value to set")
	utils.LogIfError(CmdScorecardsUpdateTeamsHierarchyLevel.MarkFlagRequired("id"))
	utils.LogIfError(CmdScorecardsUpdateTeamsHierarchyLevel.MarkFlagRequired("hierarchyLevel"))
}
