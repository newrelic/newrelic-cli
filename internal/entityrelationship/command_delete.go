package entityrelationship

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/common"
	"github.com/newrelic/newrelic-client-go/v2/pkg/entityrelationship"
)

var (
	deleteSourceEntityGUID string
	deleteTargetEntityGUID string
	deleteRelationtype     string
)

var CmdEntityRelationshipDelete = &cobra.Command{
	Use:   "delete",
	Short: "Delete entityrelationship",
	Long:  `Delete entityrelationship via the New Relic API.`,
	Example: `# Delete entityrelationship
newrelic entityrelationship delete

# Delete with --sourceEntityGuid
newrelic entityrelationship delete --sourceEntityGuid value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.EntityRelationship.EntityRelationshipUserDefinedDeleteWithContext(utils.SignalCtx, common.EntityGUID(deleteSourceEntityGUID), common.EntityGUID(deleteTargetEntityGUID), entityrelationship.EntityRelationshipEdgeType(deleteRelationtype))
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdEntityRelationshipDelete)
	CmdEntityRelationshipDelete.Flags().StringVar(&deleteSourceEntityGUID, "sourceEntityGuid", "", "sourceEntityGuid")
	CmdEntityRelationshipDelete.Flags().StringVar(&deleteTargetEntityGUID, "targetEntityGuid", "", "targetEntityGuid")
	CmdEntityRelationshipDelete.Flags().StringVar(&deleteRelationtype, "relationtype", "", "relationtype (one of: BUILT_FROM, BYPASS_CALLS, CALLS, CONNECTS_TO, CONSUMES, CONTAINS, HOSTS, IS, …)")
	utils.LogIfError(CmdEntityRelationshipDelete.MarkFlagRequired("sourceEntityGuid"))
	utils.LogIfError(CmdEntityRelationshipDelete.MarkFlagRequired("targetEntityGuid"))
	utils.LogIfError(CmdEntityRelationshipDelete.MarkFlagRequired("relationtype"))
}
