package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateTeamsOrganizationSettingsID                    string
	updateTeamsOrganizationSettingsIsEnabled             bool
	updateTeamsOrganizationSettingsMaxHierarchyLevel     int
)

var CmdScorecardsUpdateTeamsOrganizationSettings = &cobra.Command{
	Use:   "update-teams-organization-settings",
	Short: "Update the teams organization settings entity",
	Long:  "Update the teams organization settings entity via the New Relic Scorecards API.",
	Example: `# Update teams organization settings entity
newrelic scorecards update-teams-organization-settings --id <entityId> --isEnabled true

# Update teams organization settings entity with a max hierarchy level
newrelic scorecards update-teams-organization-settings --id <entityId> --isEnabled true --maxHierarchyLevel 5`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementTeamsOrganizationSettingsEntityUpdateInput{
			IsEnabled:         updateTeamsOrganizationSettingsIsEnabled,
			MaxHierarchyLevel: updateTeamsOrganizationSettingsMaxHierarchyLevel,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateTeamsOrganizationSettingsWithContext(utils.SignalCtx, updateTeamsOrganizationSettingsID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsUpdateTeamsOrganizationSettings)
	CmdScorecardsUpdateTeamsOrganizationSettings.Flags().StringVar(&updateTeamsOrganizationSettingsID, "id", "", "ID of the teams organization settings entity to update")
	CmdScorecardsUpdateTeamsOrganizationSettings.Flags().BoolVar(&updateTeamsOrganizationSettingsIsEnabled, "isEnabled", false, "Whether teams organization settings is enabled")
	CmdScorecardsUpdateTeamsOrganizationSettings.Flags().IntVar(&updateTeamsOrganizationSettingsMaxHierarchyLevel, "maxHierarchyLevel", 0, "Maximum hierarchy level for teams organization settings")
	utils.LogIfError(CmdScorecardsUpdateTeamsOrganizationSettings.MarkFlagRequired("id"))
}
