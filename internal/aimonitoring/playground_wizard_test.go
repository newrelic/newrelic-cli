//go:build unit

package aimonitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// step is one expected question and the answer to give.
type step struct {
	kind   string // input, multiline, select, multiselect, confirm
	asks   string // part of the question
	answer interface{}
	after  func() // runs after the answer, for example to edit a file
}

type scriptedPrompter struct {
	t     *testing.T
	steps []step
	seen  []string
}

func (p *scriptedPrompter) next(kind, message string) step {
	p.t.Helper()
	p.seen = append(p.seen, kind+": "+message)
	require.NotEmpty(p.t, p.steps, "unexpected question: %s: %s", kind, message)

	s := p.steps[0]
	p.steps = p.steps[1:]
	require.Equal(p.t, s.kind, kind, "question was %q", message)
	require.Contains(p.t, message, s.asks)

	return s
}

func (p *scriptedPrompter) Input(message, def string, validate func(string) error) (string, error) {
	s := p.next("input", message)
	if s.after != nil {
		defer s.after()
	}

	if err, ok := s.answer.(error); ok {
		return "", err
	}

	val := def
	if str, ok := s.answer.(string); ok {
		val = str
	}

	if validate != nil {
		require.NoError(p.t, validate(val), "the answer %q must pass the check", val)
	}

	return val, nil
}

func (p *scriptedPrompter) Select(message string, options []string, def int) (int, error) {
	s := p.next("select", message)
	if err, ok := s.answer.(error); ok {
		return 0, err
	}

	i := s.answer.(int)
	require.Less(p.t, i, len(options))

	return i, nil
}

func (p *scriptedPrompter) MultiSelect(message string, options []string, min, max int) ([]int, error) {
	s := p.next("multiselect", message)
	if err, ok := s.answer.(error); ok {
		return nil, err
	}

	return s.answer.([]int), nil
}

func (p *scriptedPrompter) Confirm(message string, def bool) (bool, error) {
	s := p.next("confirm", message)
	if s.after != nil {
		defer s.after()
	}

	if err, ok := s.answer.(error); ok {
		return false, err
	}

	return s.answer.(bool), nil
}

func (p *scriptedPrompter) Editor(message, text, ext string) (string, error) {
	s := p.next("editor", message)
	if err, ok := s.answer.(error); ok {
		return "", err
	}

	if f, ok := s.answer.(func(string) string); ok {
		return f(text), nil
	}

	return s.answer.(string), nil
}

// wizardEvaluators answers the wizard's evaluator reads: two managed evaluators (one of them "coming soon") and one
// custom evaluator of account 1.
type wizardEvaluators struct{}

func (wizardEvaluators) ManagedConfigGUID(context.Context, int) (string, error) { return "CFG", nil }

func (wizardEvaluators) ManagedConfig(context.Context, string) (*aimonitoring.EntityManagementAiEvaluationConfigEntity, error) {
	return managedConfig(managedItem("TOXICITY", true), managedItem("FAITHFULNESS", true)), nil
}

func (wizardEvaluators) CustomEvaluators(context.Context) ([]*aimonitoring.EntityManagementCustomEvaluationEntity, error) {
	return []*aimonitoring.EntityManagementCustomEvaluationEntity{customEval("guid-1", "Billing Judge", "1", scopeAccount)}, nil
}

func (wizardEvaluators) CustomEvaluatorJudges(context.Context) (map[string]customEvaluatorJudge, bool, error) {
	return nil, false, nil
}

func (wizardEvaluators) ModelIDs(context.Context, string) (map[string]bool, error) { return nil, nil }

// wizardGraph answers the wizard's lookups.
type wizardGraph struct {
	typesBlocked  bool
	modelsBlocked bool
	queries       []string
}

const (
	wizProviders = `{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"","entities":[
	 {"id":"P1","name":"my-openai","providerType":"OPENAI","scope":{"id":"1","type":"ACCOUNT"}},
	 {"id":"P2","name":"claude-prod","providerType":"ANTHROPIC","scope":{"id":"1","type":"ACCOUNT"}},
	 {"id":"P9","name":"nerd","providerType":"NERD_COMPLETION","scope":{"id":"1","type":"ACCOUNT"}}]}}}}`
	wizModels = `{"actor":{"aiMonitoring":{"modelsForProvider":{"models":[
	 {"id":"gpt-4o","name":"GPT-4o","parameters":[
	   {"key":"temperature","name":"Temperature","description":"Randomness","type":"FLOAT","defaultValue":"1","minValue":0,"maxValue":2},
	   {"key":"maxCompletionTokens","name":"Max completion tokens","type":"INT","defaultValue":"4096","minValue":1,"maxValue":16384},
	   {"key":"reasoningEffort","name":"Reasoning effort","type":"STRING","defaultValue":"medium","allowedValues":["low","medium","high"]},
	   {"key":"stop","name":"Stop sequence","type":"STRING"}]},
	 {"id":"gpt-4o-mini","name":"GPT-4o mini"}]}}}}`
)

func (g *wizardGraph) fn() playgroundGraphFunc {
	return func(_ context.Context, q string, _ map[string]interface{}, resp interface{}) error {
		g.queries = append(g.queries, q)

		var body string

		switch {
		case strings.Contains(q, "modelsForProvider"):
			if g.modelsBlocked {
				return errors.New(`Cannot query field "aiMonitoring" on type "Actor"`)
			}

			body = wizModels
		case strings.Contains(q, "AI_PROVIDER_CONFIG") && strings.Contains(q, "providerType"):
			if g.typesBlocked {
				return errors.New(`Cannot query field "providerType"`)
			}

			body = wizProviders
		case strings.Contains(q, "AI_PROVIDER_CONFIG"):
			body = strings.ReplaceAll(wizProviders, `"providerType":"OPENAI",`, "")
			body = strings.ReplaceAll(body, `"providerType":"ANTHROPIC",`, "")
		default:
			return errors.New("unexpected query: " + q)
		}

		return json.Unmarshal([]byte(body), resp)
	}
}

func newWizard(t *testing.T, g *wizardGraph, steps []step) (*playgroundWizard, *scriptedPrompter, *bytes.Buffer) {
	t.Helper()

	p := &scriptedPrompter{t: t, steps: steps}
	out := &bytes.Buffer{}

	return &playgroundWizard{graph: g.fn(), accountID: 1, prompt: p, out: out, datasets: defaultFakeDatasets(), evaluators: wizardEvaluators{}}, p, out
}

func TestWizardEvaluatorTypes(t *testing.T) {
	cases := map[string]struct {
		kind    int
		offered []string
	}{
		"both":    {2, []string{"Toxicity (managed)", "Billing Judge (custom)"}},
		"managed": {0, []string{"Toxicity"}},
		"custom":  {1, []string{"Billing Judge"}},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			w, _, _ := newWizard(t, &wizardGraph{}, nil)

			var offered []string

			w.prompt = &capturePrompter{confirm: true,
				onSelect: func(string, []string) int { return tc.kind },
				onMulti: func(opts []string) []int {
					offered = opts

					return []int{0}
				}}

			ids, err := w.askEvaluators(context.Background())
			require.NoError(t, err)
			assert.Equal(t, tc.offered, offered, "only the chosen types are offered, and coming-soon ones never")
			assert.Len(t, ids, 1)
		})
	}

	t.Run("pressing Enter without Space says so", func(t *testing.T) {
		w, _, out := newWizard(t, &wizardGraph{}, nil)
		w.prompt = &capturePrompter{confirm: true,
			onSelect: func(string, []string) int { return 0 },
			onMulti:  func([]string) []int { return nil }}

		ids, err := w.askEvaluators(context.Background())
		require.NoError(t, err)
		assert.Empty(t, ids)
		assert.Contains(t, out.String(), "No evaluator selected")
	})
}

type capturePrompter struct {
	confirm  bool
	onMulti  func([]string) []int
	onSelect func(message string, options []string) int
}

func (c *capturePrompter) Input(string, string, func(string) error) (string, error) { return "", nil }
func (c *capturePrompter) Select(m string, o []string, _ int) (int, error) {
	if c.onSelect != nil {
		return c.onSelect(m, o), nil
	}

	return 0, nil
}
func (c *capturePrompter) Confirm(string, bool) (bool, error) { return c.confirm, nil }
func (c *capturePrompter) MultiSelect(_ string, o []string, _, _ int) ([]int, error) {
	return c.onMulti(o), nil
}
func (c *capturePrompter) Editor(string, string, string) (string, error) { return "", nil }

func TestReadPlaygroundDatasetFile(t *testing.T) {
	dir := t.TempDir()
	write := func(s string) string {
		p := filepath.Join(dir, "d.json")
		require.NoError(t, os.WriteFile(p, []byte(s), 0o600))

		return p
	}

	_, problems := readPlaygroundDatasetFile(filepath.Join(dir, "missing.json"))
	require.Len(t, problems, 1)
	assert.Contains(t, problems[0], "cannot be read")

	_, problems = readPlaygroundDatasetFile(write(`{"datasetEntityGuid":"x","rows":["1"],"extra":1}`))
	require.Len(t, problems, 1)
	assert.Contains(t, problems[0], "not valid JSON for a dataset")

	_, problems = readPlaygroundDatasetFile(write(`{"datasetEntityGuid":"","datasetEntityVersion":"v","rows":["1"]}`))
	assert.Equal(t, []string{"datasetEntityGuid is required"}, problems)

	_, problems = readPlaygroundDatasetFile(write(`{"datasetEntityGuid":"x","datasetEntityVersion":"v","rows":[]}`))
	assert.Equal(t, []string{"rows needs at least one row position"}, problems)

	ds, problems := readPlaygroundDatasetFile(write(`{"datasetEntityGuid":"x","datasetEntityVersion":"3","rows":[" 1 ","2"]}`))
	assert.Empty(t, problems)
	assert.Equal(t, &playgroundRunDataset{DatasetEntityGuid: "x", DatasetEntityVersion: "3", Rows: []string{"1", "2"}}, ds)

	_, problems = readPlaygroundDatasetFile(write(`{"datasetEntityGuid":"x","rows":["1"]}`))
	require.Len(t, problems, 1, "the service requires the version")
	assert.Contains(t, problems[0], "datasetEntityVersion is required")

	_, problems = readPlaygroundDatasetFile(write(`{"datasetEntityGuid":"x","datasetEntityVersion":"v","rows":["0","1","2","3","4","5"]}`))
	require.Len(t, problems, 1)
	assert.Equal(t, "a run can use at most 5 rows, the dataset lists 6", problems[0])
}

func TestTheDatasetExampleListsEveryProblemAtOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "d.json")
	require.NoError(t, os.WriteFile(path, playgroundDatasetExampleJSON(), 0o600))

	ds, problems := readPlaygroundDatasetFile(path)
	assert.Nil(t, ds)
	require.Len(t, problems, 3, "an untouched example fails on the id, the version and the row")
	assert.Contains(t, problems[0], "datasetEntityGuid still has the example text")
	assert.Contains(t, problems[1], "datasetEntityVersion still has the example text")
	assert.Contains(t, problems[2], "rows[0] still has the example text")
}

func TestCheckPlaygroundDatasetFlagsEmptyAndExampleRows(t *testing.T) {
	_, problems := checkPlaygroundDataset(playgroundDatasetExample{DatasetEntityGuid: "x", DatasetEntityVersion: "v", Rows: []string{"1", " ", "<a row>", "2"}})
	assert.Equal(t, []string{"rows[1] is empty", "rows[2] still has the example text: use the position of a row (0 is the first)"}, problems)
}

func TestCheckPlaygroundDatasetRowsAreWholeNumbersFromZero(t *testing.T) {
	_, problems := checkPlaygroundDataset(playgroundDatasetExample{DatasetEntityGuid: "x", DatasetEntityVersion: "v", Rows: []string{"0", "r1", "-1", "2.5", "2"}})
	require.Len(t, problems, 3)
	assert.Contains(t, problems[0], `rows[1] "r1" is not a row position`)
	assert.Contains(t, problems[1], `rows[2] "-1" is not a row position`)
	assert.Contains(t, problems[2], `rows[3] "2.5" is not a row position`)

	_, problems = checkPlaygroundDataset(playgroundDatasetExample{DatasetEntityGuid: "x", DatasetEntityVersion: "v", Rows: []string{"2", "1", "2"}})
	assert.Equal(t, []string{"rows[2] repeats row 2"}, problems)

	ds, problems := checkPlaygroundDataset(playgroundDatasetExample{DatasetEntityGuid: "x", DatasetEntityVersion: "v", Rows: []string{" 0 ", "007", "3"}})
	assert.Empty(t, problems)
	assert.Equal(t, []string{"0", "7", "3"}, ds.Rows, "rows are kept as clean numbers")
}

func TestWizardCancel(t *testing.T) {
	g := &wizardGraph{}
	w, _, _ := newWizard(t, g, []step{
		{"input", "Variant name", errPlaygroundWizardCancelled, nil},
	})

	_, err := w.run(context.Background())
	assert.ErrorIs(t, err, errPlaygroundWizardCancelled)
}

func TestWizardNeedsAProvider(t *testing.T) {
	w := &playgroundWizard{accountID: 1, out: &bytes.Buffer{}, prompt: &scriptedPrompter{t: t}}
	w.graph = func(_ context.Context, q string, _ map[string]interface{}, resp interface{}) error {
		return json.Unmarshal([]byte(`{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"","entities":[]}}}}`), resp)
	}

	_, err := w.run(context.Background())
	assert.ErrorContains(t, err, "no model providers")
}

func TestVariantNameRules(t *testing.T) {
	used := []string{"Variant A", "Fast"}

	cases := map[string]string{
		"":                       "required",
		"   ":                    "required",
		strings.Repeat("x", 101): "maximum of 100",
		"a@b":                    "special characters",
		`say "hi"`:               "special characters",
		"a,b":                    "special characters",
		"a/b":                    "special characters",
		`a\b`:                    "special characters",
		"fast":                   "already exists",
		"  VARIANT a ":           "already exists",
	}

	for name, want := range cases {
		err := validatePlaygroundVariantName(name, used)
		require.Error(t, err, "%q", name)
		assert.Contains(t, err.Error(), want, "%q", name)
	}

	assert.NoError(t, validatePlaygroundVariantName("Strict billing", used))
	assert.NoError(t, validatePlaygroundVariantName(strings.Repeat("x", 100), used), "100 characters is allowed")
	assert.NoError(t, validatePlaygroundVariantName("a-b_c (2)", used))
}

func TestNextVariantName(t *testing.T) {
	assert.Equal(t, "Variant A", nextPlaygroundVariantName(nil))
	assert.Equal(t, "Variant B", nextPlaygroundVariantName([]string{"Variant A"}))
	assert.Equal(t, "Variant A", nextPlaygroundVariantName([]string{"Mine"}))
	assert.Equal(t, "Variant C", nextPlaygroundVariantName([]string{"variant a", "Variant B"}), "the check ignores case")
}

func TestRunSummary(t *testing.T) {
	s := playgroundRunSummary(playgroundRunInput{
		Variations: []playgroundRunVariation{{LabelName: "A", ModelID: "gpt-4o"}},
		Dataset:    &playgroundRunDataset{DatasetEntityGuid: "DS", Rows: []string{"1", "2"}},
		Evaluators: []string{"x"},
	})
	assert.Contains(t, s, "A: model gpt-4o")
	assert.Contains(t, s, "dataset: DS (2 rows)")
	assert.Contains(t, s, "evaluators: 1")
}

// ---------------------------------------------------------------------------
// The run / save / edit menu
// ---------------------------------------------------------------------------

func reviewInput() playgroundRunInput {
	return playgroundRunInput{
		Variations: []playgroundRunVariation{{
			LabelName: "Variant A", ProviderID: "P1", ModelID: "gpt-4o",
			Messages: []playgroundRunMessage{{"USER", "hi"}},
		}},
		Evaluators: []string{"TOXICITY"},
	}
}

func reviewWizard(t *testing.T, steps []step) (*playgroundWizard, *scriptedPrompter, *bytes.Buffer) {
	t.Helper()

	return newWizard(t, &wizardGraph{}, steps)
}

func TestReviewShowsTheRunAndRuns(t *testing.T) {
	w, p, out := reviewWizard(t, []step{{"select", "What do you want to do", 0, nil}})

	in, err := w.review(reviewInput())
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Equal(t, "gpt-4o", in.Variations[0].ModelID)
	assert.Contains(t, out.String(), "Run summary", "the summary is shown")
	assert.Contains(t, out.String(), `"modelId": "gpt-4o"`, "and the whole config")
}

func TestReviewCancel(t *testing.T) {
	w, _, _ := reviewWizard(t, []step{{"select", "What do you want to do", 3, nil}})

	_, err := w.review(reviewInput())
	assert.ErrorIs(t, err, errPlaygroundWizardCancelled)
}

func TestReviewSaveThenRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "saved.json")
	w, p, out := reviewWizard(t, []step{
		{"select", "What do you want to do", 1, nil},
		{"input", "File to save", path, nil},
		{"select", "What do you want to do", 0, nil}, // back at the menu: now run it
	})

	_, err := w.review(reviewInput())
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Contains(t, out.String(), "Start it later with")

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	saved, err := parsePlaygroundRunFile(data)
	require.NoError(t, err, "the saved file can be given to --file")
	assert.Equal(t, "gpt-4o", saved.Variations[0].ModelID)

	info, _ := os.Stat(path)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), "the file holds prompts, so only the owner can read it")
}

func TestReviewSaveWillNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "saved.json")
	require.NoError(t, os.WriteFile(path, []byte("keep me"), 0o600))

	w, _, out := reviewWizard(t, []step{
		{"select", "What do you want to do", 1, nil},
		{"input", "File to save", path, nil},
		{"select", "What do you want to do", 3, nil},
	})

	_, err := w.review(reviewInput())
	assert.ErrorIs(t, err, errPlaygroundWizardCancelled)
	assert.Contains(t, out.String(), "already exists")

	data, _ := os.ReadFile(path)
	assert.Equal(t, "keep me", string(data))
}

func TestReviewEdit(t *testing.T) {
	change := func(text string) string {
		assert.Contains(t, text, `"modelId": "gpt-4o"`, "the editor starts with the current run")

		return strings.Replace(text, "gpt-4o", "gpt-4o-mini", 1)
	}

	w, p, _ := reviewWizard(t, []step{
		{"select", "What do you want to do", 2, nil},
		{"editor", "Edit the run", change, nil},
		{"select", "What do you want to do", 0, nil},
	})

	in, err := w.review(reviewInput())
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Equal(t, "gpt-4o-mini", in.Variations[0].ModelID, "the edit is used")
}

func TestReviewBadEditIsNotUsed(t *testing.T) {
	cases := map[string]string{
		"not json":       "this is not json",
		"unknown key":    `{"variatoins": []}`,
		"fails the rule": `{"variations":[{"providerId":"P1","modelId":"m","messages":[{"role":"SYSTEM","content":"x"}]}]}`,
	}

	for name, edited := range cases {
		t.Run(name, func(t *testing.T) {
			w, _, out := reviewWizard(t, []step{
				{"select", "What do you want to do", 2, nil},
				{"editor", "Edit the run", edited, nil},
				{"select", "What do you want to do", 0, nil},
			})

			in, err := w.review(reviewInput())
			require.NoError(t, err)
			assert.Contains(t, out.String(), "The edit was not used")
			assert.Equal(t, "gpt-4o", in.Variations[0].ModelID, "the run before the edit is kept")
		})
	}
}

func TestReviewWillNotStartAnInvalidRun(t *testing.T) {
	bad := reviewInput()
	bad.Variations[0].Messages = []playgroundRunMessage{{"SYSTEM", "no user message"}}

	w, _, out := reviewWizard(t, []step{
		{"select", "What do you want to do", 0, nil},
		{"select", "What do you want to do", 3, nil},
	})

	_, err := w.review(bad)
	assert.ErrorIs(t, err, errPlaygroundWizardCancelled)
	assert.Contains(t, out.String(), "The run cannot start")
}

// ---------------------------------------------------------------------------
// Models used in earlier runs
// ---------------------------------------------------------------------------

func pastRunsFake(t *testing.T, configs map[string]string) playgroundNRQLFunc {
	t.Helper()

	return func(_ context.Context, q string) ([]nrdb.NRDBResult, error) {
		if strings.Contains(q, "SELECT run_id, started_at") {
			rows := []nrdb.NRDBResult{}
			// newest first: run-3, run-2, run-1
			for i, id := range []string{"run-3", "run-2", "run-1"} {
				rows = append(rows, nrdb.NRDBResult{"run_id": id, "started_at": float64(3000 - i*1000)})
			}

			return rows, nil
		}

		for id, cfg := range configs {
			if strings.Contains(q, "run_id = '"+id+"'") {
				return []nrdb.NRDBResult{blobRow("blob-"+id, "gzip", 1, gzipB64(t, cfg))}, nil
			}
		}

		return nil, nil
	}
}

func TestListPastModelsForProvider(t *testing.T) {
	nrql := pastRunsFake(t, map[string]string{
		"run-3": `{"variations":[{"providerId":"P1","modelId":"gpt-4o","modelParams":[{"key":"temperature","value":"0.2"}]},{"providerId":"P2","modelId":"claude"}]}`,
		"run-2": `{"variations":[{"providerId":"P1","modelId":"gpt-4o","modelParams":[{"key":"temperature","value":"1.0"}]},{"providerId":"P1","modelId":"gpt-4o-mini"}]}`,
		// run-1 has no stored config
	})

	got, err := listPastModelsForProvider(context.Background(), nrql, 7, "P1")
	require.NoError(t, err)
	assert.Equal(t, []playgroundPastModel{
		{ModelID: "gpt-4o", Params: []playgroundRunKV{{"temperature", "0.2"}}}, // the newest run's settings
		{ModelID: "gpt-4o-mini"},
	}, got, "each model once, newest first, only for this provider")
}

func TestConfirmHintWritesBothLettersTheSameWay(t *testing.T) {
	assert.Equal(t, "(y/n, Enter for no)", confirmHint(false))
	assert.Equal(t, "(y/n, Enter for yes)", confirmHint(true))
}
