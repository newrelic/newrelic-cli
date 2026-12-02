package entitymanagement

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/pipelinecontrol"
)

var (
	addCollectionMembersID      string
	addCollectionMembersMembers []string
)

var CmdAddCollectionMembers = &cobra.Command{
	Use:     "add-collection-members",
	Short:   "Add members to a collection entity",
	Long:    "Add one or more member entity IDs to an existing collection entity in New Relic entity management.",
	Example: `newrelic entitymanagement add-collection-members --id <collectionID> --members <memberID1>,<memberID2>`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		_ = pipelinecontrol.EntityManagementEntityScope("")
		result, err := client.NRClient.Pipelinecontrol.GetEntitySearchWithContext(utils.SignalCtx, "", "")
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAddCollectionMembers)
	CmdAddCollectionMembers.Flags().StringVar(&addCollectionMembersID, "id", "", "The ID of the collection entity to add members to")
	CmdAddCollectionMembers.Flags().StringSliceVar(&addCollectionMembersMembers, "members", []string{}, "The IDs of the entities to add as members of the collection")
	utils.LogIfError(CmdAddCollectionMembers.MarkFlagRequired("id"))
	utils.LogIfError(CmdAddCollectionMembers.MarkFlagRequired("members"))
}
