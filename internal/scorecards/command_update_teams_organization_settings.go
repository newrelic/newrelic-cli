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

var CmdScorecardsUpdateTeamsOrganizationSettings = &cobra.Command{
	Use:   "update-teams-organization-settings",
	Short: "Update an existing teams organization settings entity",
	Long:  "Update an existing teams organization settings entity via the New Relic Entity Management API.",
	Example: `# Update a teams organization settings entity
newrelic scorecards update-teams-organization-settings --id <organizationSettingsID>

# Update a teams organization settings entity with name
newrelic scorecards update-teams-organization-settings --id <organizationSettingsID> --name my-settings`,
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
	Command.AddCommand(CmdScorecardsUpdateTeamsOrganizationSettings)
	CmdScorecardsUpdateTeamsOrganizationSettings.Flags().StringVar(&updateTeamsOrganizationSettingsID, "id", "", "ID of the teams organization settings entity to update")
	CmdScorecardsUpdateTeamsOrganizationSettings.Flags().StringVar(&updateTeamsOrganizationSettingsName, "name", "", "Name of the teams organization settings entity")
	utils.LogIfError(CmdScorecardsUpdateTeamsOrganizationSettings.MarkFlagRequired("id"))
}
