package aimonitoring

import (
	"context"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var cmdPlaygroundEvaluators = &cobra.Command{
	Use:   "evaluators",
	Short: "List the evaluators an AI Monitoring playground run can use",
	Long: `List the evaluators an AI Monitoring playground run can use

The evaluators command lists two kinds of evaluators of the active account:

  managed  the built-in evaluators, read from the account's evaluation config.
           The id is the evaluator type, for example TOXICITY.
  custom   the evaluators created in the account. The id is the entity id.

For every evaluator it shows the id, the name and the type. Use the id in the
"evaluators" list of a playground run. A managed evaluator that is switched off
in the account's evaluation config is not listed.

A managed evaluator also has a status: "available", or "coming soon" for the
ones the playground UI greys out because their results are not wired up yet.

A custom evaluator that is still being set up cannot be told apart from a
finished one with an API key, so it is listed too, without a status.
`,
	Example: `newrelic aimonitoring playground evaluators`,
	Args:    cobra.NoArgs,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		evaluators, err := runPlaygroundEvaluators(utils.SignalCtx)
		utils.LogIfFatal(err)

		if len(evaluators) == 0 {
			log.Info("no evaluators were found")
		}

		utils.LogIfFatal(output.Print(evaluators))
	},
}

func runPlaygroundEvaluators(ctx context.Context) ([]playgroundEvaluator, error) {
	accountID := configAPI.RequireActiveProfileAccountID()
	graph := func(ctx context.Context, query string, variables map[string]interface{}, resp interface{}) error {
		return client.NRClient.NerdGraph.QueryWithResponseAndContext(ctx, query, variables, resp)
	}

	return listPlaygroundEvaluators(ctx, graph, accountID)
}

func init() {
	cmdPlayground.AddCommand(cmdPlaygroundEvaluators)
}
