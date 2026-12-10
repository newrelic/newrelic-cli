package aimonitoring

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"

	"github.com/newrelic/newrelic-cli/internal/client"
	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	playgroundHistorySince      string
	playgroundHistoryLimit      int
	playgroundHistoryModels     []string
	playgroundHistoryEvaluators []string
)

var cmdPlaygroundHistory = &cobra.Command{
	Use:   "history",
	Short: "List your past AI Monitoring playground runs",
	Long: `List your past AI Monitoring playground runs

The history command lists the playground runs you started, newest first, like
the run history table in the playground. For every run it shows the run id,
when it started, its latest status, the variants (label and model), the
evaluators, and the names of the input variables. The values of the variables
are never shown.

--model and --evaluator keep only the runs that use one of the given models or
evaluators. They are applied before --limit: older runs are read until enough
matching runs are found, or until 200 runs have been checked.

Evaluators are the ones that produced a result for the run, as in the UI.
Managed evaluators are shown by their label (for example "Answer relevancy")
and can be filtered by that label or by their stored name (ANSWER_RELEVANCY).
Custom evaluators keep their name.

The data is read from NRDB, so a run can only be listed for as long as the
account keeps its events (30 days on most accounts).

Warnings go to stderr and the JSON result to stdout.
`,
	Example: `newrelic aimonitoring playground history
newrelic aimonitoring playground history --since "7 days ago" --limit 10
newrelic aimonitoring playground history --model gpt-4o,gpt-4.1 --evaluator toxicity`,
	Args:   cobra.NoArgs,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		runs, err := runPlaygroundHistory(utils.SignalCtx, playgroundHistorySince, playgroundHistoryLimit, playgroundHistoryModels, playgroundHistoryEvaluators)
		utils.LogIfFatal(err)

		if len(runs) == 0 {
			log.Info("no playground runs were found")
		}

		utils.LogIfFatal(output.Print(runs))
	},
}

type playgroundUserResponse struct {
	Actor struct {
		User struct {
			ID json.Number `json:"id"`
		} `json:"user"`
	} `json:"actor"`
}

func currentUserID(ctx context.Context) (int64, error) {
	var resp playgroundUserResponse

	err := client.NRClient.NerdGraph.QueryWithResponseAndContext(ctx, `query { actor { user { id } } }`, nil, &resp)
	if err != nil {
		return 0, fmt.Errorf("failed to read the current user: %w", err)
	}

	id, err := strconv.ParseInt(resp.Actor.User.ID.String(), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("the current user id %q is not a number", resp.Actor.User.ID.String())
	}

	return id, nil
}

func runPlaygroundHistory(ctx context.Context, since string, limit int, models, evaluators []string) ([]playgroundHistoryRun, error) {
	sinceExpr, err := parsePlaygroundSince(since)
	if err != nil {
		return nil, err
	}

	limit, err = parsePlaygroundHistoryLimit(limit)
	if err != nil {
		return nil, err
	}

	accountID := configAPI.RequireActiveProfileAccountID()
	nrql := func(ctx context.Context, query string) ([]nrdb.NRDBResult, error) {
		res, queryErr := client.NRClient.Nrdb.QueryWithContext(ctx, accountID, nrdb.NRQL(query))
		if queryErr != nil {
			return nil, queryErr
		}

		return res.Results, nil
	}

	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	return listPlaygroundHistory(ctx, nrql, userID, playgroundHistoryOptions{
		since:      sinceExpr,
		limit:      limit,
		models:     splitFilterValues(models),
		evaluators: splitFilterValues(evaluators),
		progress:   os.Stderr,
	})
}

func init() {
	cmdPlayground.AddCommand(cmdPlaygroundHistory)

	cmdPlaygroundHistory.Flags().StringVar(&playgroundHistorySince, "since", playgroundHistoryDefaultSince, `how far back to look, such as 7d, 12h, "30 days ago" or 2026-11-01`)
	cmdPlaygroundHistory.Flags().IntVar(&playgroundHistoryLimit, "limit", playgroundHistoryDefaultLimit, fmt.Sprintf("the maximum number of runs to list (1 to %d)", playgroundHistoryMaxLimit))
	cmdPlaygroundHistory.Flags().StringSliceVar(&playgroundHistoryModels, "model", nil, "only runs that use one of these model ids, comma separated")
	cmdPlaygroundHistory.Flags().StringSliceVar(&playgroundHistoryEvaluators, "evaluator", nil, "only runs that use one of these evaluators, comma separated")
}
