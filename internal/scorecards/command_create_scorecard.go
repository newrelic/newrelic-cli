package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	createScorecardName      string
	createScorecardAccountID int
)

var CmdCreateScorecard = &cobra.Command{
	Use:   "create-scorecard",
	Short: "Create a new scorecard entity",
	Long:  "Create a new scorecard entity via the New Relic Scorecards API.",
	Example: `# Create a scorecard with a name
newrelic scorecards create-scorecard --name my-scorecard --accountId 12345`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementScorecardEntityCreateInput{
			Name:      createScorecardName,
			AccountID: createScorecardAccountID,
		}
		result, err := client.NRClient.Scorecards.EntityManagementCreateScorecardWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateScorecard)
	CmdCreateScorecard.Flags().StringVar(&createScorecardName, "name", "", "Name of the scorecard entity")
	CmdCreateScorecard.Flags().IntVar(&createScorecardAccountID, "accountId", 0, "Account ID for the scorecard entity")
	utils.LogIfError(CmdCreateScorecard.MarkFlagRequired("name"))
}
