package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	createTeamName      string
	createTeamAccountID int
)

var CmdCreateTeam = &cobra.Command{
	Use:   "create-team",
	Short: "Create a new team entity",
	Long:  "Create a new team entity via the New Relic Scorecards API.",
	Example: `# Create a team with a name
newrelic scorecards create-team --name my-team --accountId 12345`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementTeamEntityCreateInput{
			Name:      createTeamName,
			AccountID: createTeamAccountID,
		}
		result, err := client.NRClient.Scorecards.EntityManagementCreateTeamWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateTeam)
	CmdCreateTeam.Flags().StringVar(&createTeamName, "name", "", "Name of the team entity")
	CmdCreateTeam.Flags().IntVar(&createTeamAccountID, "accountId", 0, "Account ID for the team entity")
	utils.LogIfError(CmdCreateTeam.MarkFlagRequired("name"))
}
