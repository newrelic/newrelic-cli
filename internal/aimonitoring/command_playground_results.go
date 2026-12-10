package aimonitoring

import (
	"context"
	"fmt"
	"os"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"

	"github.com/newrelic/newrelic-cli/internal/client"
	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	playgroundResultsRunID   string
	playgroundResultsWait    bool
	playgroundResultsTimeout string

	playgroundResultsLLMResponse       bool
	playgroundResultsEvaluatorResponse bool
)

var cmdPlaygroundResults = &cobra.Command{
	Use:   "results",
	Short: "Read the results of an AI Monitoring playground run",
	Long: `Read the results of an AI Monitoring playground run

The results command prints one entry for every completion of the run (one
variation run against one input): the response, latency, token counts and
the score, pass/fail and threshold of every evaluator.

Without --wait the command prints what is stored right now. With --wait it
polls until the run has finished: the run status is SUCCESS or FAILED, every
variation x input has a completion, and every evaluator has a result for
every completion. It checks after 2s, then backs off to every 10s.

Use --llm-response to print only what the model produced (response, latency
and token counts), or --evaluator-response to print only what the evaluators
said (score, pass/fail and threshold). Each entry keeps its variation, input
and status. Without either flag, or with both, everything is printed.

Progress is written to stderr and the JSON result to stdout, so the output
can be piped. Responses longer than 4096 characters are read in full from
the blob stored with the event; if that blob cannot be read the entry has
"responseTruncated": true.

Exit codes:
  0  the run finished (or, without --wait, the stored results were printed)
  1  the run failed, or the command could not read the run
  2  --timeout passed before the run finished; partial results are printed

If the wait is interrupted (Ctrl-C) or the reads keep failing, the results read
so far are printed too, and the exit code is 1.
`,
	Example: `newrelic aimonitoring playground results --run-id <runId>
newrelic aimonitoring playground results --run-id <runId> --wait --timeout 5m
newrelic aimonitoring playground results --run-id <runId> --llm-response
newrelic aimonitoring playground results --run-id <runId> --evaluator-response`,
	Args:   cobra.NoArgs,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		results, err := runPlaygroundResults(utils.SignalCtx, playgroundResultsRunID, playgroundResultsWait, playgroundResultsTimeout)
		if err != nil && hasPlaygroundResults(results) {
			// The poll was interrupted (Ctrl-C, or repeated read errors): keep what was read.
			if printErr := output.Print(filterPlaygroundResults(results, playgroundResultsLLMResponse, playgroundResultsEvaluatorResponse)); printErr != nil {
				log.Warn(printErr)
			}
		}
		utils.LogIfFatal(err)

		utils.LogIfFatal(output.Print(filterPlaygroundResults(results, playgroundResultsLLMResponse, playgroundResultsEvaluatorResponse)))

		if code := playgroundExitCode(results.State); code != 0 {
			os.Exit(code)
		}
	},
}

func runPlaygroundResults(ctx context.Context, runID string, wait bool, timeout string) (playgroundResults, error) {
	if err := validatePlaygroundRunID(runID); err != nil {
		return playgroundResults{}, err
	}

	timeoutDuration, err := parsePlaygroundTimeout(timeout)
	if err != nil {
		return playgroundResults{}, err
	}

	accountID := configAPI.RequireActiveProfileAccountID()
	nrql := func(ctx context.Context, query string) ([]nrdb.NRDBResult, error) {
		res, queryErr := client.NRClient.Nrdb.QueryWithContext(ctx, accountID, nrdb.NRQL(query))
		if queryErr != nil {
			return nil, queryErr
		}

		return res.Results, nil
	}

	meta, err := loadPlaygroundRunMeta(ctx, nrql, runID)
	if err != nil {
		return playgroundResults{}, err
	}

	results, err := getPlaygroundResults(ctx, nrql, meta, playgroundPollOptions{
		wait:     wait,
		timeout:  timeoutDuration,
		progress: os.Stderr,
	})
	if err != nil {
		return results, fmt.Errorf("failed to read the results of run %s: %w", runID, err)
	}

	return results, nil
}

func init() {
	cmdPlayground.AddCommand(cmdPlaygroundResults)

	cmdPlaygroundResults.Flags().StringVar(&playgroundResultsRunID, "run-id", "", "the ID of the playground run")
	cmdPlaygroundResults.Flags().BoolVar(&playgroundResultsWait, "wait", false, "poll until the run has finished")
	cmdPlaygroundResults.Flags().StringVar(&playgroundResultsTimeout, "timeout", playgroundDefaultTimeout.String(), "with --wait, how long to wait before giving up, such as 90s or 3m")
	cmdPlaygroundResults.Flags().BoolVar(&playgroundResultsLLMResponse, "llm-response", false, "print only the model's response, latency and token counts")
	cmdPlaygroundResults.Flags().BoolVar(&playgroundResultsEvaluatorResponse, "evaluator-response", false, "print only the evaluator scores and verdicts")
	utils.LogIfError(cmdPlaygroundResults.MarkFlagRequired("run-id"))
}
