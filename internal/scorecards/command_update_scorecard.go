package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateScorecardID   string
	updateScorecardName string
)

var CmdUpdateScorecard = &cobra.Command{
	Use:   "update-scorecard",
	Short: "Update an existing scorecard entity",
	Long:  "Update an existing scorecard entity via the New Relic Scorecards API.",
	Example: `# Update a scorecard with a new name
newrelic scorecards update-scorecard --id abc-123 --name my-updated-scorecard`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementScorecardEntityUpdateInput{
			Name: updateScorecardName,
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
	utils.LogIfError(CmdUpdateScorecard.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateScorecard.MarkFlagRequired("name"))
}
