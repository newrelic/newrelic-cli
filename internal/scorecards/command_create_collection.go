package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/scorecards"
)

var (
	createCollectionName      string
	createCollectionAccountID int
)

var CmdCreateCollection = &cobra.Command{
	Use:   "create-collection",
	Short: "Create a new collection entity",
	Long:  "Create a new collection entity via the New Relic Scorecards API.",
	Example: `# Create a collection with a name
newrelic scorecards create-collection --name my-collection --accountId 12345`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := scorecards.EntityManagementCollectionEntityCreateInput{
			Name:      createCollectionName,
			AccountID: createCollectionAccountID,
		}
		result, err := client.NRClient.Scorecards.EntityManagementCreateCollectionWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateCollection)
	CmdCreateCollection.Flags().StringVar(&createCollectionName, "name", "", "Name of the collection entity")
	CmdCreateCollection.Flags().IntVar(&createCollectionAccountID, "accountId", 0, "Account ID for the collection entity")
	utils.LogIfError(CmdCreateCollection.MarkFlagRequired("name"))
}
