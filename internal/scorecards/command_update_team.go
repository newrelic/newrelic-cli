package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateTeamID     string
	updateTeamName   string
	updateTeamDomain string
	updateTeamType   string
)

var CmdUpdateTeam = &cobra.Command{
	Use:   "update-team",
	Short: "Update an existing team entity",
	Long:  "Update an existing team entity via the New Relic Scorecards API.",
	Example: `# Update a team entity
newrelic scorecards update-team --id <teamID> --name my-team

# Update a team entity with domain and type
newrelic scorecards update-team --id <teamID> --name my-team --domain MY_DOMAIN --type MY_TYPE`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementTeamEntityUpdateInput{
			Name:   updateTeamName,
			Domain: updateTeamDomain,
			Type:   updateTeamType,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateTeamWithContext(utils.SignalCtx, updateTeamID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateTeam)
	CmdUpdateTeam.Flags().StringVar(&updateTeamID, "id", "", "ID of the team entity to update")
	CmdUpdateTeam.Flags().StringVar(&updateTeamName, "name", "", "Name of the team entity")
	CmdUpdateTeam.Flags().StringVar(&updateTeamDomain, "domain", "", "Domain of the team entity")
	CmdUpdateTeam.Flags().StringVar(&updateTeamType, "type", "", "Type of the team entity")
	utils.LogIfError(CmdUpdateTeam.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateTeam.MarkFlagRequired("name"))
}
