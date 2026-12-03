package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	createScorecardName   string
	createScorecardDomain string
	createScorecardType   string
)

var CmdScorecardsCreateScorecard = &cobra.Command{
	Use:   "create-scorecard",
	Short: "Create a new scorecard entity",
	Long:  "Create a new scorecard entity via the New Relic Scorecards API.",
	Example: `# Create a scorecard entity
newrelic scorecards create-scorecard --name my-scorecard

# Create a scorecard entity with domain and type
newrelic scorecards create-scorecard --name my-scorecard --domain DOMAIN --type TYPE`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementScorecardEntityCreateInput{
			Name:   createScorecardName,
			Domain: createScorecardDomain,
			Type:   createScorecardType,
		}
		result, err := client.NRClient.Scorecards.EntityManagementCreateScorecardWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsCreateScorecard)
	CmdScorecardsCreateScorecard.Flags().StringVar(&createScorecardName, "name", "", "Name of the scorecard entity")
	CmdScorecardsCreateScorecard.Flags().StringVar(&createScorecardDomain, "domain", "", "Domain of the scorecard entity")
	CmdScorecardsCreateScorecard.Flags().StringVar(&createScorecardType, "type", "", "Type of the scorecard entity")
	utils.LogIfError(CmdScorecardsCreateScorecard.MarkFlagRequired("name"))
}
