package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	servicearchintelligence "github.com/newrelic/newrelic-client-go/v2/pkg/servicearchintelligence"
)

var (
	updateTeamsOrganizationSettingsID string
)

var CmdScorecardsUpdateTeamsOrganizationSettings = &cobra.Command{
	Use:   "update-teams-organization-settings",
	Short: "Update the organization settings of a teams entity",
	Long:  "Update the organization settings of a teams entity via the New Relic Scorecards API.",
	Example: `# Update the organization settings of a teams entity
newrelic scorecards update-teams-organization-settings --id <id>

# Update the organization settings of a teams entity with a specific ID
newrelic scorecards update-teams-organization-settings --id <id>`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicearchintelligence.EntityManagementTeamsOrganizationSettingsEntityUpdateInput{}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateTeamsOrganizationSettingsWithContext(utils.SignalCtx, updateTeamsOrganizationSettingsID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsUpdateTeamsOrganizationSettings)
	CmdScorecardsUpdateTeamsOrganizationSettings.Flags().StringVar(&updateTeamsOrganizationSettingsID, "id", "", "ID of the teams organization settings entity to update")
	utils.LogIfError(CmdScorecardsUpdateTeamsOrganizationSettings.MarkFlagRequired("id"))
}
