package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	servicearchintelligence "github.com/newrelic/newrelic-client-go/v2/pkg/servicearchintelligence"
)

var (
	createCollectionName string
)

var CmdScorecardsCreateCollection = &cobra.Command{
	Use:   "create-collection",
	Short: "Create a new collection entity",
	Long:  "Create a new collection entity via the New Relic Scorecards API.",
	Example: `# Create a collection entity
newrelic scorecards create-collection --name my-collection`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicearchintelligence.EntityManagementCollectionEntityCreateInput{
			Name: createCollectionName,
		}
		result, err := client.NRClient.Scorecards.EntityManagementCreateCollectionWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsCreateCollection)
	CmdScorecardsCreateCollection.Flags().StringVar(&createCollectionName, "name", "", "Name of the collection entity")
	utils.LogIfError(CmdScorecardsCreateCollection.MarkFlagRequired("name"))
}
