package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateTeamsOrganizationSettingsID     string
	updateTeamsOrganizationSettingsName   string
	updateTeamsOrganizationSettingsDomain string
	updateTeamsOrganizationSettingsType   string
)

var CmdUpdateTeamsOrganizationSettings = &cobra.Command{
	Use:   "update-teams-organization-settings",
	Short: "Update an existing teams organization settings entity",
	Long:  "Update an existing teams organization settings entity via the New Relic Scorecards API.",
	Example: `# Update a teams organization settings entity
newrelic scorecards update-teams-organization-settings --id <entityID>

# Update a teams organization settings entity with name and domain
newrelic scorecards update-teams-organization-settings --id <entityID> --name my-settings --domain MY_DOMAIN`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementTeamsOrganizationSettingsEntityUpdateInput{
			Name:   updateTeamsOrganizationSettingsName,
			Domain: updateTeamsOrganizationSettingsDomain,
			Type:   updateTeamsOrganizationSettingsType,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateTeamsOrganizationSettingsWithContext(utils.SignalCtx, updateTeamsOrganizationSettingsID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateTeamsOrganizationSettings)
	CmdUpdateTeamsOrganizationSettings.Flags().StringVar(&updateTeamsOrganizationSettingsID, "id", "", "ID of the teams organization settings entity to update")
	CmdUpdateTeamsOrganizationSettings.Flags().StringVar(&updateTeamsOrganizationSettingsName, "name", "", "Name of the teams organization settings entity")
	CmdUpdateTeamsOrganizationSettings.Flags().StringVar(&updateTeamsOrganizationSettingsDomain, "domain", "", "Domain of the teams organization settings entity")
	CmdUpdateTeamsOrganizationSettings.Flags().StringVar(&updateTeamsOrganizationSettingsType, "type", "", "Type of the teams organization settings entity")
	utils.LogIfError(CmdUpdateTeamsOrganizationSettings.MarkFlagRequired("id"))
}
