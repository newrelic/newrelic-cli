package aimonitoring

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"

	"github.com/newrelic/newrelic-cli/internal/client"
	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	playgroundRunFile    string
	playgroundRunWait    bool
	playgroundRunTimeout string
	playgroundRunDryRun  bool
	playgroundRunExample bool
)

var cmdPlaygroundRun = &cobra.Command{
	Use:   "run",
	Short: "Start an AI Monitoring playground run",
	Long: `Start an AI Monitoring playground run

The run command starts a run in the active account and prints its run id. Without
--file it asks for everything in the terminal, one question at a time: a name,
the model provider, the model, the system prompt and the user prompt of each
variant (a later variant can reuse the model and prompts of the previous one),
then optionally a dataset and the evaluators. With --file it reads the run from
a JSON or YAML file instead.

From a file: the command finds (or creates) your playground entity, starts the run and
prints its run id. The file has the same shape as the output of "playground config", so a past
run can be repeated or changed:

  newrelic aimonitoring playground config --run-id <runId> --output-file run.yaml
  newrelic aimonitoring playground run --file run.yaml

The file holds the variations (provider, model, messages and model parameters),
the inputs that fill the {{placeholders}} of the messages, the evaluators, and
optionally a dataset. Use "--file -" to read it from standard input.

The input is checked against the limits of the playground before anything is
sent: up to 5 variations and 5 inputs, 1 to 11 messages of up to 40,000 characters
per variation, and a USER message in every variation. With --dry-run the file
is only checked and printed, and nothing is created or started.

Without --wait the command prints the run id and returns; read the results later
with "playground results --run-id <runId>". With --wait it polls until the run
has finished and prints the results, like "playground results --wait".

Exit codes:
  0  the run was started (with --wait: and it finished)
  1  the run could not be started, or it failed
  2  --timeout passed before the run finished; partial results are printed
`,
	Example: `newrelic aimonitoring playground run
newrelic aimonitoring playground run --file run.yaml
newrelic aimonitoring playground run --file run.yaml --wait --timeout 5m
newrelic aimonitoring playground run --file run.yaml --dry-run`,
	Args:   cobra.NoArgs,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		if playgroundRunExample {
			fmt.Print(playgroundRunConfigExample)

			return
		}

		if playgroundRunFile == "" && !term.IsTerminal(int(os.Stdin.Fd())) {
			utils.LogIfFatal(errors.New("no terminal to ask questions in: pass --file (or use --example to see a correct config)"))
		}

		out, state, err := runPlaygroundRun(utils.SignalCtx, playgroundRunFile, playgroundRunWait, playgroundRunTimeout, playgroundRunDryRun)

		var configErr *playgroundConfigError
		if errors.As(err, &configErr) {
			fmt.Fprint(os.Stderr, "Error: "+configErr.Error())
			os.Exit(1)
		}

		if errors.Is(err, errPlaygroundWizardCancelled) {
			log.Info("run cancelled")

			return
		}

		utils.LogIfFatal(err)

		utils.LogIfFatal(output.Print(out))

		if code := playgroundExitCode(state); code != 0 {
			os.Exit(code)
		}
	},
}

func readPlaygroundRunFile(path string) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(os.Stdin)
	}

	return os.ReadFile(path)
}

// runPlaygroundRun returns what to print and the final state of the run (empty when it was not waited for).
func runPlaygroundRun(ctx context.Context, path string, wait bool, timeout string, dryRun bool) (interface{}, string, error) {
	timeoutDuration, err := parsePlaygroundTimeout(timeout)
	if err != nil {
		return nil, "", err
	}

	accountID := configAPI.RequireActiveProfileAccountID()
	graph := func(ctx context.Context, query string, variables map[string]interface{}, resp interface{}) error {
		return client.NRClient.NerdGraph.QueryWithResponseAndContext(ctx, query, variables, resp)
	}

	var parsed playgroundRunInput

	interactive := path == ""

	var data []byte

	if !interactive {
		data, err = readPlaygroundRunFile(path)
		if err != nil {
			return nil, "", fmt.Errorf("failed to read the run file: %w", err)
		}
	}

	if interactive {
		wiz := &playgroundWizard{graph: graph, accountID: accountID, prompt: terminalPrompter{}, out: os.Stderr, datasetFile: playgroundDatasetExampleFile}

		// Optional: the models of earlier runs are offered when the model list cannot be read.
		if uid, uerr := currentUserID(ctx); uerr == nil {
			wiz.userID = uid
			wiz.nrql = func(ctx context.Context, query string) ([]nrdb.NRDBResult, error) {
				res, queryErr := client.NRClient.Nrdb.QueryWithContext(ctx, accountID, nrdb.NRQL(query))
				if queryErr != nil {
					return nil, queryErr
				}

				return res.Results, nil
			}
		}

		parsed, err = wiz.run(ctx)
		if err == nil {
			if dryRun {
				fmt.Fprint(os.Stderr, playgroundRunSummary(parsed))
			} else {
				parsed, err = wiz.review(parsed)
			}
		}
	} else if isPlaygroundRunConfig(data) {
		cfg, cfgErr := parsePlaygroundRunConfig(data)
		if cfgErr != nil {
			return nil, "", cfgErr
		}

		parsed, err = loadPlaygroundRunInput(ctx, graph, accountID, path, cfg)
	} else {
		parsed, err = parsePlaygroundRunFile(data)
	}

	if err != nil {
		return nil, "", err
	}

	in := normalizePlaygroundRunInput(parsed)
	if err := validatePlaygroundRunInput(in); err != nil {
		return nil, "", err
	}

	if dryRun {
		return in, "", nil
	}

	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, "", err
	}

	entityGUID, err := getOrCreatePlaygroundEntity(ctx, graph, accountID, userID)
	if err != nil {
		return nil, "", err
	}

	runID, err := startPlaygroundRun(ctx, graph, in, entityGUID)
	if err != nil {
		return nil, "", err
	}

	if !wait {
		return playgroundStartedRun{RunID: runID}, "", nil
	}

	nrql := func(ctx context.Context, query string) ([]nrdb.NRDBResult, error) {
		res, queryErr := client.NRClient.Nrdb.QueryWithContext(ctx, accountID, nrdb.NRQL(query))
		if queryErr != nil {
			return nil, queryErr
		}

		return res.Results, nil
	}

	opts := playgroundPollOptions{wait: true, timeout: timeoutDuration, progress: os.Stderr}
	fmt.Fprintf(os.Stderr, "started run %s\n", runID)

	meta, err := loadStartedRunMeta(ctx, nrql, runID, timeoutDuration, opts)
	if err != nil {
		return playgroundStartedRun{RunID: runID}, "", fmt.Errorf("run %s was started, but its results could not be read: %w", runID, err)
	}

	results, err := getPlaygroundResults(ctx, nrql, meta, opts)
	if err != nil {
		return results, results.State, fmt.Errorf("run %s was started, but its results could not be read: %w", runID, err)
	}

	return results, results.State, nil
}

func init() {
	cmdPlayground.AddCommand(cmdPlaygroundRun)

	cmdPlaygroundRun.Flags().StringVar(&playgroundRunFile, "file", "", "the JSON or YAML file with the run config, or - for standard input")
	cmdPlaygroundRun.Flags().BoolVar(&playgroundRunExample, "example", false, "print a correct run config and exit")
	cmdPlaygroundRun.Flags().BoolVar(&playgroundRunWait, "wait", false, "poll until the run has finished and print its results")
	cmdPlaygroundRun.Flags().StringVar(&playgroundRunTimeout, "timeout", playgroundDefaultTimeout.String(), "with --wait, how long to wait before giving up, such as 90s or 3m")
	cmdPlaygroundRun.Flags().BoolVar(&playgroundRunDryRun, "dry-run", false, "check the file and print the run input, without starting anything")
}
