package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/servicearchintelligence"
)

var (
	updateTeamID   string
	updateTeamName string
)

var CmdScorecardsUpdateTeam = &cobra.Command{
	Use:   "update-team",
	Short: "Update an existing team entity",
	Long:  "Update an existing team entity via the New Relic Entity Management API.",
	Example: `# Update a team entity by ID
newrelic scorecards update-team --id <teamID> --name my-updated-team`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicearchintelligence.EntityManagementTeamEntityUpdateInput{
			Name: updateTeamName,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateTeamWithContext(utils.SignalCtx, updateTeamID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsUpdateTeam)
	CmdScorecardsUpdateTeam.Flags().StringVar(&updateTeamID, "id", "", "ID of the team entity to update")
	CmdScorecardsUpdateTeam.Flags().StringVar(&updateTeamName, "name", "", "Name of the team entity")
	utils.LogIfError(CmdScorecardsUpdateTeam.MarkFlagRequired("id"))
}
