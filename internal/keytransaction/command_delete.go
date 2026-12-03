package keytransaction

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/keytransaction"
)

var (
	deleteGUID string
)

var CmdKeyTransactionDelete = &cobra.Command{
	Use:   "delete",
	Short: "Delete keytransaction",
	Long:  `Delete keytransaction via the New Relic API.`,
	Example: `# Delete keytransaction
newrelic keytransaction delete

# Delete with --guid
newrelic keytransaction delete --guid value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.KeyTransaction.KeyTransactionDeleteWithContext(utils.SignalCtx, keytransaction.EntityGUID(deleteGUID))
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdKeyTransactionDelete)
	CmdKeyTransactionDelete.Flags().StringVar(&deleteGUID, "guid", "", "guid")
	utils.LogIfError(CmdKeyTransactionDelete.MarkFlagRequired("guid"))
}
