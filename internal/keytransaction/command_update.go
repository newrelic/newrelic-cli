package keytransaction

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/keytransaction"
)

var (
	updateApdexTarget        float64
	updateBrowserApdexTarget float64
	updateGUID               string
	updateName               string
)

var CmdKeyTransactionUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update a New Relic key transaction",
	Long:    "Update a New Relic key transaction with the specified GUID.",
	Example: `newrelic keytransaction update --guid <guid> --name "My Key Transaction" --apdexTarget 0.5 --browserApdexTarget 0.5`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.KeyTransaction.KeyTransactionUpdateWithContext(
			utils.SignalCtx,
			updateApdexTarget,
			updateBrowserApdexTarget,
			keytransaction.EntityGUID(updateGUID),
			updateName,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdKeyTransactionUpdate)
	CmdKeyTransactionUpdate.Flags().Float64Var(&updateApdexTarget, "apdexTarget", 0, "Apdex target for the key transaction")
	CmdKeyTransactionUpdate.Flags().Float64Var(&updateBrowserApdexTarget, "browserApdexTarget", 0, "Browser Apdex target for the key transaction")
	CmdKeyTransactionUpdate.Flags().StringVar(&updateGUID, "guid", "", "GUID of the key transaction to update")
	CmdKeyTransactionUpdate.Flags().StringVar(&updateName, "name", "", "Name of the key transaction")
	utils.LogIfError(CmdKeyTransactionUpdate.MarkFlagRequired("guid"))
	utils.LogIfError(CmdKeyTransactionUpdate.MarkFlagRequired("name"))
}
