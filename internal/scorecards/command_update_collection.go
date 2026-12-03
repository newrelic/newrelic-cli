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
	updateCollectionDomain string
	updateCollectionType string
)

var CmdUpdateCollection = &cobra.Command{
	Use:   "update-collection",
	Short: "Update an existing collection entity",
	Long:  "Update an existing collection entity via the New Relic Scorecards API.",
	Example: `# Update a collection entity
newrelic scorecards update-collection --id <collectionID> --name my-collection

# Update a collection entity with domain and type
newrelic scorecards update-collection --id <collectionID> --name my-collection --domain MY_DOMAIN --type MY_TYPE`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementCollectionEntityUpdateInput{
			Name:   updateCollectionName,
			Domain: updateCollectionDomain,
			Type:   updateCollectionType,
		}
		result, err := client.NRClient.Scorecards.EntityManagementUpdateCollectionWithContext(utils.SignalCtx, input, updateCollectionID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateCollection)
	CmdUpdateCollection.Flags().StringVar(&updateCollectionID, "id", "", "ID of the collection entity to update")
	CmdUpdateCollection.Flags().StringVar(&updateCollectionName, "name", "", "Name of the collection entity")
	CmdUpdateCollection.Flags().StringVar(&updateCollectionDomain, "domain", "", "Domain of the collection entity")
	CmdUpdateCollection.Flags().StringVar(&updateCollectionType, "type", "", "Type of the collection entity")
	utils.LogIfError(CmdUpdateCollection.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdateCollection.MarkFlagRequired("name"))
}
