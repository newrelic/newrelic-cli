package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/servicearchintelligence"
)

var (
	updateTeamsHierarchyLevelID   string
	updateTeamsHierarchyLevelName string
)

var CmdUpdateTeamsHierarchyLevel = &cobra.Command{
	Use:   "update-teams-hierarchy-level",
	Short: "Update the hierarchy level of a teams entity",
	Long:  "Update the hierarchy level of a teams entity via the New Relic Scorecards API.",
	Example: `# Update the hierarchy level of a teams entity
newrelic scorecards update-teams-hierarchy-level --id <entity-id> --name "Level Name"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicearchintelligence.EntityManagementTeamsHierarchyLevelEntityUpdateInput{
			Name: updateTeamsHierarchyLevelName,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateTeamsHierarchyLevelWithContext(utils.SignalCtx, updateTeamsHierarchyLevelID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateTeamsHierarchyLevel)
	CmdUpdateTeamsHierarchyLevel.Flags().StringVar(&updateTeamsHierarchyLevelID, "id", "", "ID of the teams entity to update hierarchy level for")
	CmdUpdateTeamsHierarchyLevel.Flags().StringVar(&updateTeamsHierarchyLevelName, "name", "", "Name for the teams hierarchy level entity")
	utils.LogIfError(CmdUpdateTeamsHierarchyLevel.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateTeamsHierarchyLevel.MarkFlagRequired("name"))
}
