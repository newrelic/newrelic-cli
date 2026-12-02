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

var CmdScorecardsUpdateScorecard = &cobra.Command{
	Use:   "update-scorecard",
	Short: "Update an existing scorecard entity",
	Long:  "Update an existing scorecard entity via the New Relic Entity Management API.",
	Example: `# Update a scorecard entity by ID
newrelic scorecards update-scorecard --id <scorecardID> --name my-updated-scorecard

# Update a scorecard entity with a description
newrelic scorecards update-scorecard --id <scorecardID> --description "Updated description"`,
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
	Command.AddCommand(CmdScorecardsUpdateScorecard)
	CmdScorecardsUpdateScorecard.Flags().StringVar(&updateScorecardID, "id", "", "ID of the scorecard entity to update")
	CmdScorecardsUpdateScorecard.Flags().StringVar(&updateScorecardName, "name", "", "Name of the scorecard entity")
	CmdScorecardsUpdateScorecard.Flags().StringVar(&updateScorecardDescription, "description", "", "Description of the scorecard entity")
	utils.LogIfError(CmdScorecardsUpdateScorecard.MarkFlagRequired("id"))
}
