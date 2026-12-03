package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/servicearchintelligence"
)

var (
	updateScorecardID          string
	updateScorecardName        string
	updateScorecardDescription string
)

var CmdUpdateScorecard = &cobra.Command{
	Use:   "update-scorecard",
	Short: "Update an existing scorecard entity",
	Long:  "Update an existing scorecard entity via the New Relic Scorecards API.",
	Example: `# Update a scorecard entity
newrelic scorecards update-scorecard --id <scorecard-id> --name my-updated-scorecard

# Update a scorecard entity with a description
newrelic scorecards update-scorecard --id <scorecard-id> --name my-updated-scorecard --description "Updated description"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicearchintelligence.EntityManagementScorecardEntityUpdateInput{
			Name:        updateScorecardName,
			Description: updateScorecardDescription,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateScorecardWithContext(utils.SignalCtx, updateScorecardID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateScorecard)
	CmdUpdateScorecard.Flags().StringVar(&updateScorecardID, "id", "", "ID of the scorecard entity to update")
	CmdUpdateScorecard.Flags().StringVar(&updateScorecardName, "name", "", "New name for the scorecard entity")
	CmdUpdateScorecard.Flags().StringVar(&updateScorecardDescription, "description", "", "New description for the scorecard entity")
	utils.LogIfError(CmdUpdateScorecard.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateScorecard.MarkFlagRequired("name"))
}
