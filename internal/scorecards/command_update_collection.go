package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/servicearchintelligence"
)

var (
	updateCollectionID   string
	updateCollectionName string
)

var CmdUpdateCollection = &cobra.Command{
	Use:   "update-collection",
	Short: "Update an existing collection entity",
	Long:  "Update an existing collection entity via the New Relic Scorecards API.",
	Example: `# Update a collection entity
newrelic scorecards update-collection --id <collection-id> --name my-updated-collection`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicearchintelligence.EntityManagementCollectionEntityUpdateInput{
			Name: updateCollectionName,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateCollectionWithContext(utils.SignalCtx, input, updateCollectionID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateCollection)
	CmdUpdateCollection.Flags().StringVar(&updateCollectionID, "id", "", "ID of the collection entity to update")
	CmdUpdateCollection.Flags().StringVar(&updateCollectionName, "name", "", "New name for the collection entity")
	utils.LogIfError(CmdUpdateCollection.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateCollection.MarkFlagRequired("name"))
}
