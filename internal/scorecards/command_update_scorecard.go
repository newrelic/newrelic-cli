package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateScorecardID          string
	updateScorecardName        string
	updateScorecardDescription string
)

var CmdScorecardsUpdateScorecard = &cobra.Command{
	Use:   "update-scorecard",
	Short: "Update an existing scorecard entity",
	Long:  "Update an existing scorecard entity via the New Relic Scorecards API.",
	Example: `# Update a scorecard entity
newrelic scorecards update-scorecard --id <scorecardId> --name my-updated-scorecard

# Update a scorecard entity with a new description
newrelic scorecards update-scorecard --id <scorecardId> --name my-scorecard --description "Updated description"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementScorecardEntityUpdateInput{
			Name:        updateScorecardName,
			Description: updateScorecardDescription,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateScorecardWithContext(utils.SignalCtx, updateScorecardID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsUpdateScorecard)
	CmdScorecardsUpdateScorecard.Flags().StringVar(&updateScorecardID, "id", "", "ID of the scorecard entity to update")
	CmdScorecardsUpdateScorecard.Flags().StringVar(&updateScorecardName, "name", "", "New name for the scorecard entity")
	CmdScorecardsUpdateScorecard.Flags().StringVar(&updateScorecardDescription, "description", "", "New description for the scorecard entity")
	utils.LogIfError(CmdScorecardsUpdateScorecard.MarkFlagRequired("id"))
	utils.LogIfError(CmdScorecardsUpdateScorecard.MarkFlagRequired("name"))
}
