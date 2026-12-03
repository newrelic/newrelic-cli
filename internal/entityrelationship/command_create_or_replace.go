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
	createSourceEntityGUID string
	createTargetEntityGUID string
	createRelationtype     string
)

var CmdEntityRelationshipCreateOrReplace = &cobra.Command{
	Use:   "create-or-replace",
	Short: "Create entityrelationship",
	Long:  `Create entityrelationship via the New Relic API.`,
	Example: `# Create entityrelationship
newrelic entityrelationship create

# Create with --sourceEntityGuid
newrelic entityrelationship create --sourceEntityGuid value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.EntityRelationship.EntityRelationshipUserDefinedCreateOrReplaceWithContext(utils.SignalCtx, common.EntityGUID(createSourceEntityGUID), common.EntityGUID(createTargetEntityGUID), entityrelationship.EntityRelationshipEdgeType(createRelationtype))
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdEntityRelationshipCreateOrReplace)
	CmdEntityRelationshipCreateOrReplace.Flags().StringVar(&createSourceEntityGUID, "sourceEntityGuid", "", "sourceEntityGuid")
	CmdEntityRelationshipCreateOrReplace.Flags().StringVar(&createTargetEntityGUID, "targetEntityGuid", "", "targetEntityGuid")
	CmdEntityRelationshipCreateOrReplace.Flags().StringVar(&createRelationtype, "relationtype", "", "relationtype (one of: BUILT_FROM, BYPASS_CALLS, CALLS, CONNECTS_TO, CONSUMES, CONTAINS, HOSTS, IS, …)")
	utils.LogIfError(CmdEntityRelationshipCreateOrReplace.MarkFlagRequired("sourceEntityGuid"))
	utils.LogIfError(CmdEntityRelationshipCreateOrReplace.MarkFlagRequired("targetEntityGuid"))
	utils.LogIfError(CmdEntityRelationshipCreateOrReplace.MarkFlagRequired("relationtype"))
}
