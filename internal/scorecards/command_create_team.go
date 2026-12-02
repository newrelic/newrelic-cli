package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/servicearchintelligence"
)

var (
	createTeamName        string
	createTeamDescription string
)

var CmdScorecardsCreateTeam = &cobra.Command{
	Use:   "create-team",
	Short: "Create a new team entity",
	Long:  "Create a new team entity via the New Relic Entity Management API.",
	Example: `# Create a team entity
newrelic scorecards create-team --name my-team

# Create a team entity with a description
newrelic scorecards create-team --name my-team --description "My team"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicearchintelligence.EntityManagementTeamEntityCreateInput{
			Name:        createTeamName,
			Description: createTeamDescription,
		}
		result, err := client.NRClient.Scorecards.EntityManagementCreateTeamWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsCreateTeam)
	CmdScorecardsCreateTeam.Flags().StringVar(&createTeamName, "name", "", "Name of the team entity")
	CmdScorecardsCreateTeam.Flags().StringVar(&createTeamDescription, "description", "", "Description of the team entity")
	utils.LogIfError(CmdScorecardsCreateTeam.MarkFlagRequired("name"))
}
