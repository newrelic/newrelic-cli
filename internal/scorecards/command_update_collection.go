package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	updateCollectionID   string
	updateCollectionName string
)

var CmdScorecardsUpdateCollection = &cobra.Command{
	Use:   "update-collection",
	Short: "Update an existing collection entity",
	Long:  "Update an existing collection entity via the New Relic Scorecards API.",
	Example: `# Update a collection entity
newrelic scorecards update-collection --id <collectionId> --name my-updated-collection

# Update a collection entity with a new name
newrelic scorecards update-collection --id <collectionId> --name new-name`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementCollectionEntityUpdateInput{
			Name: updateCollectionName,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateCollectionWithContext(utils.SignalCtx, input, updateCollectionID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsUpdateCollection)
	CmdScorecardsUpdateCollection.Flags().StringVar(&updateCollectionID, "id", "", "ID of the collection entity to update")
	CmdScorecardsUpdateCollection.Flags().StringVar(&updateCollectionName, "name", "", "New name for the collection entity")
	utils.LogIfError(CmdScorecardsUpdateCollection.MarkFlagRequired("id"))
	utils.LogIfError(CmdScorecardsUpdateCollection.MarkFlagRequired("name"))
}
