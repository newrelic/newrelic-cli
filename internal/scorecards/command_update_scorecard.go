package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateScorecardID     string
	updateScorecardName   string
	updateScorecardDomain string
	updateScorecardType   string
)

var CmdUpdateScorecard = &cobra.Command{
	Use:   "update-scorecard",
	Short: "Update an existing scorecard entity",
	Long:  "Update an existing scorecard entity via the New Relic Scorecards API.",
	Example: `# Update a scorecard entity
newrelic scorecards update-scorecard --id <scorecardID> --name my-scorecard

# Update a scorecard entity with domain and type
newrelic scorecards update-scorecard --id <scorecardID> --name my-scorecard --domain MY_DOMAIN --type MY_TYPE`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementScorecardEntityUpdateInput{
			Name:   updateScorecardName,
			Domain: updateScorecardDomain,
			Type:   updateScorecardType,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateScorecardWithContext(utils.SignalCtx, updateScorecardID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateScorecard)
	CmdUpdateScorecard.Flags().StringVar(&updateScorecardID, "id", "", "ID of the scorecard entity to update")
	CmdUpdateScorecard.Flags().StringVar(&updateScorecardName, "name", "", "Name of the scorecard entity")
	CmdUpdateScorecard.Flags().StringVar(&updateScorecardDomain, "domain", "", "Domain of the scorecard entity")
	CmdUpdateScorecard.Flags().StringVar(&updateScorecardType, "type", "", "Type of the scorecard entity")
	utils.LogIfError(CmdUpdateScorecard.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateScorecard.MarkFlagRequired("name"))
}
