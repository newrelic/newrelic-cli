package nrqldroprules

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	listAccountID int
)

var CmdNrqldroprulesList = &cobra.Command{
	Use:   "list",
	Short: "List nrqldroprules",
	Long:  `List nrqldroprules via the New Relic API.`,
	Example: `# List nrqldroprules
newrelic nrqldroprules list

# List with --accountId
newrelic nrqldroprules list --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Nrqldroprules.GetListWithContext(utils.SignalCtx, listAccountID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdNrqldroprulesList)
	CmdNrqldroprulesList.Flags().IntVar(&listAccountID, "accountId", 0, "accountId")
	utils.LogIfError(CmdNrqldroprulesList.MarkFlagRequired("accountId"))
}
