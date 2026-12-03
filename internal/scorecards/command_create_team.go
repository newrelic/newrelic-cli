package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	createTeamName   string
	createTeamDomain string
	createTeamType   string
)

var CmdScorecardsCreateTeam = &cobra.Command{
	Use:   "create-team",
	Short: "Create a new team entity",
	Long:  "Create a new team entity via the New Relic Scorecards API.",
	Example: `# Create a team entity
newrelic scorecards create-team --name my-team

# Create a team entity with domain and type
newrelic scorecards create-team --name my-team --domain DOMAIN --type TYPE`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementTeamEntityCreateInput{
			Name:   createTeamName,
			Domain: createTeamDomain,
			Type:   createTeamType,
		}
		result, err := client.NRClient.Scorecards.EntityManagementCreateTeamWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsCreateTeam)
	CmdScorecardsCreateTeam.Flags().StringVar(&createTeamName, "name", "", "Name of the team entity")
	CmdScorecardsCreateTeam.Flags().StringVar(&createTeamDomain, "domain", "", "Domain of the team entity")
	CmdScorecardsCreateTeam.Flags().StringVar(&createTeamType, "type", "", "Type of the team entity")
	utils.LogIfError(CmdScorecardsCreateTeam.MarkFlagRequired("name"))
}
