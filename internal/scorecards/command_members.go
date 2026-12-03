package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	membersCollectionID string
	membersIds          []string
)

var CmdScorecardsMembers = &cobra.Command{
	Use:   "members",
	Short: "Members servicearchintelligence",
	Long:  `Members servicearchintelligence via the New Relic API.`,
	Example: `# Members servicearchintelligence
newrelic scorecards members

# Members with --collectionId
newrelic scorecards members --collectionId value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Scorecards.EntityManagementAddCollectionMembersWithContext(utils.SignalCtx, membersCollectionID, membersIds)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsMembers)
	CmdScorecardsMembers.Flags().StringVar(&membersCollectionID, "collectionId", "", "collectionId")
	CmdScorecardsMembers.Flags().StringSliceVar(&membersIds, "ids", nil, "ids")
	utils.LogIfError(CmdScorecardsMembers.MarkFlagRequired("collectionId"))
}
