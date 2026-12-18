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

	playgroundRunJSON        bool
	playgroundRunDatasetJSON bool
	playgroundRunOutputFile  string
)

var cmdPlaygroundRun = &cobra.Command{
	Use:   "run",
	Short: "Start an AI Monitoring playground run",
	Long: `Start an AI Monitoring playground run

The run command starts a run in the active account and prints its run id. Without
--file it asks for everything in the terminal, one question at a time: a name,
the model provider, the model, the system prompt and the user prompt of each
variant (write {{name}}, with two curly brackets on each side, where a value goes; a dataset column is a name) (a later variant can reuse the model and prompts of the previous one),
then optionally a dataset and the evaluators. With --file it reads the run from
a JSON or YAML file instead.

To work from a file: "run --json" saves a run template (playground-run.json), edit it, check it with
--dry-run and start it with --file. A dataset goes in its own file: "run --dataset-json"
saves a template (playground-dataset.json) and the run file points to it with "datasetFile"
(a relative path is read from the folder of the run file).
Before anything starts, the files are checked and every problem is listed with its place.

From a file: the command finds your playground entity (it asks you to open the playground in the
New Relic UI once when you have none and your API key cannot create it), starts the run and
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
newrelic aimonitoring playground run --json
newrelic aimonitoring playground run --dataset-json
newrelic aimonitoring playground run --file playground-run.json --dry-run
newrelic aimonitoring playground run --file run.yaml
newrelic aimonitoring playground run --file run.yaml --wait --timeout 5m
newrelic aimonitoring playground run --file run.yaml --dry-run`,
	Args:   cobra.NoArgs,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		if playgroundRunJSON || playgroundRunDatasetJSON {
			if playgroundRunJSON && playgroundRunDatasetJSON {
				utils.LogIfFatal(errors.New("use --json or --dataset-json, not both"))
			}

			if playgroundRunFile != "" {
				utils.LogIfFatal(errors.New("--json and --dataset-json write a template file; they cannot be combined with --file"))
			}

			path, next, err := savePlaygroundTemplate(playgroundRunOutputFile, playgroundRunDatasetJSON)
			utils.LogIfFatal(err)

			log.Infof("saved %s", path)
			fmt.Fprintln(os.Stderr, next)

			return
		}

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

// playgroundNRQLFor runs NRQL queries against the account.
func playgroundNRQLFor(accountID int) playgroundNRQLFunc {
	return func(ctx context.Context, query string) ([]nrdb.NRDBResult, error) {
		res, queryErr := client.NRClient.Nrdb.QueryWithContext(ctx, accountID, nrdb.NRQL(query))
		if queryErr != nil {
			return nil, queryErr
		}

		return res.Results, nil
	}
}

// askPlaygroundRunInput asks the questions in the terminal and returns the run input. With dryRun the summary is
// shown and nothing else is asked; otherwise the user chooses to run, save, edit or cancel.
func askPlaygroundRunInput(ctx context.Context, graph playgroundGraphFunc, accountID int, dryRun bool) (playgroundRunInput, error) {
	wiz := &playgroundWizard{graph: graph, accountID: accountID, prompt: terminalPrompter{}, out: os.Stderr, datasets: accountDatasets{accountID: accountID}, evaluators: clientEvaluatorAPI{}}

	// Optional: the models of earlier runs are offered when the model list cannot be read.
	if uid, uerr := currentUserID(ctx); uerr == nil {
		wiz.userID = uid
		wiz.nrql = playgroundNRQLFor(accountID)
	}

	parsed, err := wiz.run(ctx)
	if err != nil {
		return parsed, err
	}

	if dryRun {
		fmt.Fprint(os.Stderr, playgroundRunSummary(parsed))

		return parsed, nil
	}

	return wiz.review(parsed)
}

// readPlaygroundRunInputFile reads a run file, in the friendly config shape or the service's own.
func readPlaygroundRunInputFile(ctx context.Context, graph playgroundGraphFunc, accountID int, path string) (playgroundRunInput, error) {
	data, err := readPlaygroundRunFile(path)
	if err != nil {
		return playgroundRunInput{}, fmt.Errorf("failed to read the run file: %w", err)
	}

	if isPlaygroundRunConfig(data) {
		cfg, cfgErr := parsePlaygroundRunConfig(data)
		if cfgErr != nil {
			return playgroundRunInput{}, cfgErr
		}

		return loadPlaygroundRunInput(ctx, graph, clientEvaluatorAPI{}, accountID, path, cfg)
	}

	return parsePlaygroundRunFile(data)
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

	if path == "" {
		parsed, err = askPlaygroundRunInput(ctx, graph, accountID, dryRun)
	} else {
		parsed, err = readPlaygroundRunInputFile(ctx, graph, accountID, path)
	}

	if err != nil {
		return nil, "", err
	}

	in := normalizePlaygroundRunInput(parsed)
	if err := validatePlaygroundRunInput(in); err != nil {
		return nil, "", err
	}

	if in.Dataset != nil && len(promptVariableSet(in.Variations)) == 0 {
		fmt.Fprintln(os.Stderr, "warning: no prompt uses a {{variable}}, so the dataset rows will not change what is sent; every row runs the same prompt")
	}

	if dryRun {
		return in, "", nil
	}

	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, "", err
	}

	entityGUID, err := getOrCreatePlaygroundEntity(ctx, clientRunAPI{}, accountID, userID)
	if err != nil {
		return nil, "", err
	}

	runID, err := startPlaygroundRun(ctx, clientRunAPI{}, in, entityGUID)
	if err != nil {
		return nil, "", err
	}

	if !wait {
		return playgroundStartedRun{RunID: runID}, "", nil
	}

	nrql := playgroundNRQLFor(accountID)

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
	cmdPlaygroundRun.Flags().BoolVar(&playgroundRunJSON, "json", false, "save a run template as a JSON file to edit, instead of starting a run")
	cmdPlaygroundRun.Flags().BoolVar(&playgroundRunDatasetJSON, "dataset-json", false, "save a dataset template as a JSON file to edit, instead of starting a run")
	cmdPlaygroundRun.Flags().StringVar(&playgroundRunOutputFile, "output-file", "", "with --json or --dataset-json, the file to write (default playground-run.json or playground-dataset.json)")
	cmdPlaygroundRun.Flags().BoolVar(&playgroundRunExample, "example", false, "print a correct run config and exit")
	cmdPlaygroundRun.Flags().BoolVar(&playgroundRunWait, "wait", false, "poll until the run has finished and print its results")
	cmdPlaygroundRun.Flags().StringVar(&playgroundRunTimeout, "timeout", playgroundDefaultTimeout.String(), "with --wait, how long to wait before giving up, such as 90s or 3m")
	cmdPlaygroundRun.Flags().BoolVar(&playgroundRunDryRun, "dry-run", false, "check the file and print the run input, without starting anything")
}
