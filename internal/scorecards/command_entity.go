package scorecards

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var collectionsContainingEntityID string

var CmdScorecardsCollectionsContainingEntity = &cobra.Command{
	Use:   "collections-containing-entity",
	Short: "Get collections containing a specific entity",
	Long:  "Get all collections containing a specific entity via the New Relic Entity Management API.",
	Example: `# Get collections containing an entity by entity ID
newrelic scorecards collections-containing-entity --entityId <entityID>

# Get collections containing an entity with a specific entity ID
newrelic scorecards collections-containing-entity --entityId abc123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Scorecards.GetCollectionsContainingEntityWithContext(utils.SignalCtx, collectionsContainingEntityID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdScorecardsCollectionsContainingEntity)
	CmdScorecardsCollectionsContainingEntity.Flags().StringVar(&collectionsContainingEntityID, "entityId", "", "ID of the entity to find collections for")
	utils.LogIfError(CmdScorecardsCollectionsContainingEntity.MarkFlagRequired("entityId"))
}
