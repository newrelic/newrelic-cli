package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateTeamsHierarchyLevelID     string
	updateTeamsHierarchyLevelName   string
	updateTeamsHierarchyLevelDomain string
	updateTeamsHierarchyLevelType   string
)

var CmdUpdateTeamsHierarchyLevel = &cobra.Command{
	Use:   "update-teams-hierarchy-level",
	Short: "Update an existing teams hierarchy level entity",
	Long:  "Update an existing teams hierarchy level entity via the New Relic Scorecards API.",
	Example: `# Update a teams hierarchy level entity
newrelic scorecards update-teams-hierarchy-level --id <entityID> --name my-level

# Update a teams hierarchy level entity with domain and type
newrelic scorecards update-teams-hierarchy-level --id <entityID> --name my-level --domain MY_DOMAIN --type MY_TYPE`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementTeamsHierarchyLevelEntityUpdateInput{
			Name:   updateTeamsHierarchyLevelName,
			Domain: updateTeamsHierarchyLevelDomain,
			Type:   updateTeamsHierarchyLevelType,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateTeamsHierarchyLevelWithContext(utils.SignalCtx, updateTeamsHierarchyLevelID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateTeamsHierarchyLevel)
	CmdUpdateTeamsHierarchyLevel.Flags().StringVar(&updateTeamsHierarchyLevelID, "id", "", "ID of the teams hierarchy level entity to update")
	CmdUpdateTeamsHierarchyLevel.Flags().StringVar(&updateTeamsHierarchyLevelName, "name", "", "Name of the teams hierarchy level entity")
	CmdUpdateTeamsHierarchyLevel.Flags().StringVar(&updateTeamsHierarchyLevelDomain, "domain", "", "Domain of the teams hierarchy level entity")
	CmdUpdateTeamsHierarchyLevel.Flags().StringVar(&updateTeamsHierarchyLevelType, "type", "", "Type of the teams hierarchy level entity")
	utils.LogIfError(CmdUpdateTeamsHierarchyLevel.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateTeamsHierarchyLevel.MarkFlagRequired("name"))
}
