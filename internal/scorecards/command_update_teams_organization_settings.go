package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateTeamsOrganizationSettingsID   string
	updateTeamsOrganizationSettingsName string
)

var CmdScorecardsUpdateTeamsOrganizationSettings = &cobra.Command{
	Use:   "update-teams-organization-settings",
	Short: "Update an existing teams organization settings entity",
	Long:  "Update an existing teams organization settings entity via the New Relic Scorecards API.",
	Example: `# Update a teams organization settings entity
newrelic scorecards update-teams-organization-settings --id <entityID> --name my-org-settings`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementTeamsOrganizationSettingsEntityUpdateInput{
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
	CmdScorecardsUpdateTeamsOrganizationSettings.Flags().StringVar(&updateTeamsOrganizationSettingsName, "name", "", "New name for the teams organization settings entity")
	utils.LogIfError(CmdScorecardsUpdateTeamsOrganizationSettings.MarkFlagRequired("id"))
	utils.LogIfError(CmdScorecardsUpdateTeamsOrganizationSettings.MarkFlagRequired("name"))
}
