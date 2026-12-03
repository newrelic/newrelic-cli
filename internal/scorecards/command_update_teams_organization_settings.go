package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/servicearchintelligence"
)

var (
	updateTeamsOrganizationSettingsID   string
	updateTeamsOrganizationSettingsName string
)

var CmdUpdateTeamsOrganizationSettings = &cobra.Command{
	Use:   "update-teams-organization-settings",
	Short: "Update the organization settings for teams",
	Long:  "Update the organization settings for teams via the New Relic Scorecards API.",
	Example: `# Update the organization settings for teams
newrelic scorecards update-teams-organization-settings --id <entity-id>

# Update the organization settings for teams with a name
newrelic scorecards update-teams-organization-settings --id <entity-id> --name "My Settings"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicearchintelligence.EntityManagementTeamsOrganizationSettingsEntityUpdateInput{
			Name: updateTeamsOrganizationSettingsName,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateTeamsOrganizationSettingsWithContext(utils.SignalCtx, updateTeamsOrganizationSettingsID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateTeamsOrganizationSettings)
	CmdUpdateTeamsOrganizationSettings.Flags().StringVar(&updateTeamsOrganizationSettingsID, "id", "", "ID of the teams organization settings entity to update")
	CmdUpdateTeamsOrganizationSettings.Flags().StringVar(&updateTeamsOrganizationSettingsName, "name", "", "Name for the teams organization settings entity")
	utils.LogIfError(CmdUpdateTeamsOrganizationSettings.MarkFlagRequired("id"))
}
