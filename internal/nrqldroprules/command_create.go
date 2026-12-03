package nrqldroprules

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/nrqldroprules"
)

var (
	createAction      string
	createDescription string
	createNRQL        string
	createAccountID   int
)

var CmdCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a new NRQL drop rule",
	Long:    "Create a new NRQL drop rule for the specified account.",
	Example: "newrelic nrqldroprules create --accountId 12345 --nrql \"SELECT * FROM Log\" --action DROP_DATA",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := nrqldroprules.NRQLDropRulesCreateDropRuleInput{
			Action:      nrqldroprules.NRQLDropRulesAction(createAction),
			Description: createDescription,
			NRQL:        createNRQL,
		}
		result, err := client.NRClient.Nrqldroprules.NRQLDropRulesCreateWithContext(utils.SignalCtx, createAccountID, []nrqldroprules.NRQLDropRulesCreateDropRuleInput{input})
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreate)
	CmdCreate.Flags().IntVar(&createAccountID, "accountId", 0, "The account ID to create the drop rule in")
	CmdCreate.Flags().StringVar(&createAction, "action", "", "The action for the drop rule (e.g. DROP_DATA, DROP_ATTRIBUTES)")
	CmdCreate.Flags().StringVar(&createNRQL, "nrql", "", "The NRQL query that defines the drop rule")
	CmdCreate.Flags().StringVar(&createDescription, "description", "", "An optional description for the drop rule")
	utils.LogIfError(CmdCreate.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("action"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("nrql"))
}
