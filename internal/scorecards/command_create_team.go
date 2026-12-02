package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	servicearchintelligence "github.com/newrelic/newrelic-client-go/v2/pkg/servicearchintelligence"
)

var (
	createTeamName string
)

var CmdScorecardsCreateTeam = &cobra.Command{
	Use:   "create-team",
	Short: "Create a new team entity",
	Long:  "Create a new team entity via the New Relic Scorecards API.",
	Example: `# Create a team entity
newrelic scorecards create-team --name my-team`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicearchintelligence.EntityManagementTeamEntityCreateInput{
			Name: createTeamName,
		}
		result, err := client.NRClient.Scorecards.EntityManagementCreateTeamWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsCreateTeam)
	CmdScorecardsCreateTeam.Flags().StringVar(&createTeamName, "name", "", "Name of the team entity")
	utils.LogIfError(CmdScorecardsCreateTeam.MarkFlagRequired("name"))
}
