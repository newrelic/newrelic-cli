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

func (p *scriptedPrompter) Multiline(message string) (string, error) {
	s := p.next("multiline", message)
	if err, ok := s.answer.(error); ok {
		return "", err
	}

	return s.answer.(string), nil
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

func (p *scriptedPrompter) MultiSelect(message string, options []string) ([]int, error) {
	s := p.next("multiselect", message)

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

func (p *scriptedPrompter) Editor(message, text string) (string, error) {
	s := p.next("editor", message)
	if err, ok := s.answer.(error); ok {
		return "", err
	}

	if f, ok := s.answer.(func(string) string); ok {
		return f(text), nil
	}

	return s.answer.(string), nil
}

// wizardGraph answers the wizard's lookups.
type wizardGraph struct {
	typesBlocked  bool
	modelsBlocked bool
	queries       []string
}

const (
	wizProviders = `{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"","entities":[
	 {"id":"P1","name":"my-openai","providerType":"OPENAI","scope":{"id":"1","type":"ACCOUNT"}},
	 {"id":"P2","name":"claude-prod","providerType":"ANTHROPIC","scope":{"id":"1","type":"ACCOUNT"}}]}}}}`
	wizModels = `{"actor":{"aiMonitoring":{"modelsForProvider":{"models":[
	 {"id":"gpt-4o","name":"GPT-4o","parameters":[{"key":"temperature","defaultValue":"1"},{"key":"maxCompletionTokens","defaultValue":"4096"},{"key":"stop"}]},
	 {"id":"gpt-4o-mini","name":"GPT-4o mini"}]}}}}`
	wizManagedGuid   = `{"actor":{"entitySearch":{"results":{"entities":[{"guid":"CFG"}]}}}}`
	wizManagedEntity = `{"actor":{"entityManagement":{"entity":{"managedEvaluationsEntity":{"evaluations":[
	 {"evaluationType":"TOXICITY","enabled":true},{"evaluationType":"FAITHFULNESS","enabled":true}]}}}}}`
	wizCustom = `{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"","entities":[
	 {"id":"guid-1","name":"Billing Judge","scope":{"id":"1","type":"ACCOUNT"}}]}}}}`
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
		case strings.Contains(q, "managedEvaluationsEntity"):
			body = wizManagedEntity
		case strings.Contains(q, "entitySearch(query: $query)"):
			body = wizManagedGuid
		case strings.Contains(q, "CUSTOM_EVALUATION"):
			body = wizCustom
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

	return &playgroundWizard{graph: g.fn(), accountID: 1, prompt: p, out: out, datasetFile: filepath.Join(t.TempDir(), "ds.json")}, p, out
}

func TestWizardOneVariantWithModelList(t *testing.T) {
	g := &wizardGraph{}
	w, p, _ := newWizard(t, g, []step{
		{"input", "Variant name", nil, nil},
		{"select", "Model provider", 0, nil},
		{"select", "Model", 0, nil},
		{"multiline", "System prompt", "  be brief  ", nil},
		{"multiline", "User prompt", "say hello", nil},
		{"confirm", "another variant", false, nil},
		{"confirm", "dataset", false, nil},
		{"confirm", "evaluators", true, nil},
		{"multiselect", "type of evaluators", []int{0, 1}, nil}, // managed and custom
		{"multiselect", "Evaluators", []int{0, 1}, nil},
	})

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps, "every question was asked")

	require.Len(t, in.Variations, 1)
	v := in.Variations[0]
	assert.Equal(t, "Variant A", v.LabelName, "the default name is used")
	assert.Equal(t, "P2", v.ProviderID, "the providers are listed by name: claude-prod first")
	assert.Equal(t, "gpt-4o", v.ModelID)
	assert.Equal(t, []playgroundRunKV{{"temperature", "1"}, {"maxCompletionTokens", "4096"}}, v.ModelParams, "the defaults the model lists, and none without a default")
	assert.Equal(t, []playgroundRunMessage{{"SYSTEM", "be brief"}, {"USER", "say hello"}}, v.Messages)
	assert.Nil(t, in.Dataset)
	assert.Empty(t, in.Inputs)
	assert.Len(t, in.Evaluators, 2)
	assert.Contains(t, in.Evaluators, "guid-1")

	assert.NoError(t, validatePlaygroundRunInput(normalizePlaygroundRunInput(in)), "the answers make a valid run input")
}

func TestWizardEvaluatorTypes(t *testing.T) {
	cases := map[string]struct {
		kinds   []int
		offered []string
	}{
		"both":    {[]int{0, 1}, []string{"Toxicity (managed)", "Billing Judge (custom)"}},
		"managed": {[]int{0}, []string{"Toxicity"}},
		"custom":  {[]int{1}, []string{"Billing Judge"}},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			w, _, _ := newWizard(t, &wizardGraph{}, nil)

			var offered []string

			w.prompt = &capturePrompter{confirm: true, onMulti: func(opts []string) []int {
				if len(opts) == 2 && strings.HasPrefix(opts[0], "Managed") {
					return tc.kinds
				}

				offered = opts

				return []int{0}
			}}

			ids, err := w.askEvaluators(context.Background())
			require.NoError(t, err)
			assert.Equal(t, tc.offered, offered, "only the chosen types are offered, and coming-soon ones never")
			assert.Len(t, ids, 1)
		})
	}

	t.Run("no type chosen", func(t *testing.T) {
		w, _, out := newWizard(t, &wizardGraph{}, nil)
		w.prompt = &capturePrompter{confirm: true, onMulti: func([]string) []int { return nil }}

		ids, err := w.askEvaluators(context.Background())
		require.NoError(t, err)
		assert.Empty(t, ids)
		assert.Contains(t, out.String(), "without evaluators")
	})
}

type capturePrompter struct {
	confirm bool
	onMulti func([]string) []int
}

func (c *capturePrompter) Input(string, string, func(string) error) (string, error) { return "", nil }
func (c *capturePrompter) Multiline(string) (string, error)                         { return "", nil }
func (c *capturePrompter) Select(string, []string, int) (int, error)                { return 0, nil }
func (c *capturePrompter) Confirm(string, bool) (bool, error)                       { return c.confirm, nil }
func (c *capturePrompter) MultiSelect(_ string, o []string) ([]int, error)          { return c.onMulti(o), nil }
func (c *capturePrompter) Editor(string, string) (string, error)                    { return "", nil }

func TestWizardSecondVariantCanReuseModelAndPrompts(t *testing.T) {
	g := &wizardGraph{}
	w, p, _ := newWizard(t, g, []step{
		{"input", "Variant name", "Strict", nil},
		{"select", "Model provider", 1, nil}, // my-openai
		{"select", "Model", 1, nil},
		{"multiline", "System prompt", "sys one", nil},
		{"multiline", "User prompt", "user one", nil},
		{"confirm", "another variant", true, nil},

		{"input", "Variant name", nil, nil}, // the default is the next free name
		{"select", "Model", 0, nil},         // reuse
		{"select", "System prompt", 0, nil}, // reuse
		{"select", "User prompt", 1, nil},   // type a new one
		{"multiline", "User prompt", "user two", nil},
		{"confirm", "another variant", false, nil},
		{"confirm", "dataset", false, nil},
		{"confirm", "evaluators", false, nil},
	})

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	require.Len(t, in.Variations, 2)

	a, b := in.Variations[0], in.Variations[1]
	assert.Equal(t, "Strict", a.LabelName)
	assert.Equal(t, "P1", a.ProviderID)
	assert.Equal(t, "gpt-4o-mini", a.ModelID, "the model list is the one of the provider's type")
	assert.Equal(t, "Variant A", b.LabelName, "Variant A is free, as the first one was renamed")
	assert.Equal(t, a.ProviderID, b.ProviderID)
	assert.Equal(t, a.ModelID, b.ModelID)
	assert.Equal(t, "sys one", b.Messages[0].Content, "the system prompt was reused")
	assert.Equal(t, "user two", b.Messages[1].Content, "the user prompt was typed again")
	assert.Equal(t, "variant_2", b.VariationID)
}

func TestWizardModelListBlockedAsksForTheModelId(t *testing.T) {
	for name, g := range map[string]*wizardGraph{
		"provider type unreadable": {typesBlocked: true},
		"model list unreadable":    {modelsBlocked: true},
	} {
		t.Run(name, func(t *testing.T) {
			w, p, out := newWizard(t, g, []step{
				{"input", "Variant name", nil, nil},
				{"select", "Model provider", 0, nil},
				{"input", "Model id", "gpt-4o", nil},
				{"multiline", "System prompt", "", nil},
				{"multiline", "User prompt", "hi", nil},
				{"confirm", "another variant", false, nil},
				{"confirm", "dataset", false, nil},
				{"confirm", "evaluators", false, nil},
			})

			in, err := w.run(context.Background())
			require.NoError(t, err)
			assert.Empty(t, p.steps)

			v := in.Variations[0]
			assert.Equal(t, "gpt-4o", v.ModelID)
			assert.Equal(t, []playgroundRunMessage{{"USER", "hi"}}, v.Messages, "an empty system prompt is left out")
			assert.Equal(t, []playgroundRunKV{{"maxCompletionTokens", "16384"}, {"temperature", "1.0"}}, v.ModelParams)
			assert.Contains(t, out.String(), "Note:")
		})
	}
}

func TestWizardPlaceholdersAskForValues(t *testing.T) {
	g := &wizardGraph{}
	w, p, _ := newWizard(t, g, []step{
		{"input", "Variant name", nil, nil},
		{"select", "Model provider", 0, nil},
		{"select", "Model", 0, nil},
		{"multiline", "System prompt", "", nil},
		{"multiline", "User prompt", "Hi {{name}}, about {{topic}} and {{name}}", nil},
		{"confirm", "another variant", false, nil},
		{"confirm", "dataset", false, nil},
		{"input", "{{name}}", "Bob", nil},
		{"input", "{{topic}}", "billing", nil},
		{"confirm", "evaluators", false, nil},
	})

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps, "each placeholder is asked for once")
	assert.Equal(t, []playgroundRunInputRow{{InputID: "input_1", Values: []playgroundRunVariable{{"name", "Bob"}, {"topic", "billing"}}}}, in.Inputs)
	assert.NoError(t, validatePlaygroundRunInput(normalizePlaygroundRunInput(in)))
}

func TestWizardDatasetExampleFile(t *testing.T) {
	g := &wizardGraph{}
	var w *playgroundWizard

	edit := func(content string) func() {
		return func() { require.NoError(t, os.WriteFile(w.datasetFile, []byte(content), 0o600)) }
	}

	w, p, out := newWizard(t, g, []step{
		{"input", "Variant name", nil, nil},
		{"select", "Model provider", 0, nil},
		{"select", "Model", 0, nil},
		{"multiline", "System prompt", "", nil},
		{"multiline", "User prompt", "Hi {{name}}", nil},
		{"confirm", "another variant", false, nil},
		{"confirm", "dataset", true, nil},
		// the example is written, and still has its placeholders
		{"confirm", "edited and saved", true, nil},
		// asked again after the message; this time the file is filled in
		{"confirm", "edited and saved", true, edit(`{"datasetEntityGuid":"DS-1","datasetEntityVersion":"2","rows":["r1"," r2 "]}`)},
		{"confirm", "evaluators", false, nil},
	})

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps)

	require.NotNil(t, in.Dataset)
	assert.Equal(t, "DS-1", in.Dataset.DatasetEntityGuid)
	assert.Equal(t, "2", in.Dataset.DatasetEntityVersion)
	assert.Equal(t, []string{"r1", "r2"}, in.Dataset.Rows)
	assert.Empty(t, in.Inputs, "a dataset gives the values, so none are asked for")
	assert.Contains(t, out.String(), "datasetEntityGuid still has the example text")
	assert.Contains(t, out.String(), "<the dataset's entity id>", "the example shows < and > as they are")
	assert.NotContains(t, out.String(), `\u003c`)
	assert.Contains(t, out.String(), "I wrote an example dataset file")
}

func TestWizardDatasetDeclinedAfterTheExample(t *testing.T) {
	g := &wizardGraph{}
	w, _, out := newWizard(t, g, nil)
	w.prompt = &scriptedPrompter{t: t, steps: []step{
		{"confirm", "dataset", true, nil},
		{"confirm", "edited and saved", false, nil},
	}}

	ds, err := w.askDataset()
	require.NoError(t, err)
	assert.Nil(t, ds)
	assert.Contains(t, out.String(), "without a dataset")
}

func TestWizardDoesNotOverwriteAnExistingDatasetFile(t *testing.T) {
	g := &wizardGraph{}
	w, _, out := newWizard(t, g, nil)
	require.NoError(t, os.WriteFile(w.datasetFile, []byte(`{"datasetEntityGuid":"MINE","rows":["1"]}`), 0o600))
	w.prompt = &scriptedPrompter{t: t, steps: []step{
		{"confirm", "dataset", true, nil},
		{"confirm", "edited and saved", true, nil},
	}}

	ds, err := w.askDataset()
	require.NoError(t, err)
	assert.Equal(t, "MINE", ds.DatasetEntityGuid)
	assert.Contains(t, out.String(), "already exists")
}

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

	_, problems = readPlaygroundDatasetFile(write(`{"datasetEntityGuid":"","rows":["1"]}`))
	assert.Equal(t, []string{"datasetEntityGuid is required"}, problems)

	_, problems = readPlaygroundDatasetFile(write(`{"datasetEntityGuid":"x","rows":[]}`))
	assert.Equal(t, []string{"rows needs at least one row id"}, problems)

	ds, problems := readPlaygroundDatasetFile(write(`{"datasetEntityGuid":"x","datasetEntityVersion":"3","rows":[" 1 ","2"]}`))
	assert.Empty(t, problems)
	assert.Equal(t, &playgroundRunDataset{DatasetEntityGuid: "x", DatasetEntityVersion: "3", Rows: []string{"1", "2"}}, ds)

	ds, problems = readPlaygroundDatasetFile(write(`{"datasetEntityGuid":"x","rows":["1"]}`))
	assert.Empty(t, problems, "the version is optional")
	assert.Empty(t, ds.DatasetEntityVersion)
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
	_, problems := checkPlaygroundDataset(playgroundDatasetExample{DatasetEntityGuid: "x", Rows: []string{"1", " ", "<a row>", "2"}})
	assert.Equal(t, []string{"rows[1] is empty", "rows[2] still has the example text: use the id of a row"}, problems)
}

func TestWizardCancel(t *testing.T) {
	g := &wizardGraph{}
	w, _, _ := newWizard(t, g, []step{
		{"input", "Variant name", errPlaygroundWizardCancelled, nil},
	})

	_, err := w.run(context.Background())
	assert.ErrorIs(t, err, errPlaygroundWizardCancelled)
}

func TestWizardStopsAskingAtFiveVariants(t *testing.T) {
	g := &wizardGraph{}
	steps := []step{
		{"input", "Variant name", nil, nil},
		{"select", "Model provider", 0, nil},
		{"select", "Model", 0, nil},
		{"multiline", "System prompt", "", nil},
		{"multiline", "User prompt", "hi", nil},
		{"confirm", "another variant", true, nil},
	}

	for i := 2; i <= 5; i++ {
		steps = append(steps,
			step{"input", "Variant name", nil, nil},
			step{"select", "Model", 0, nil},             // reuse the model
			step{"multiline", "System prompt", "", nil}, // the first system prompt was empty: nothing to reuse
			step{"select", "User prompt", 0, nil},       // reuse
		)

		if i < 5 {
			steps = append(steps, step{"confirm", "another variant", true, nil})
		}
	}

	steps = append(steps, step{"confirm", "dataset", false, nil}, step{"confirm", "evaluators", false, nil})

	w, p, out := newWizard(t, g, steps)
	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Len(t, in.Variations, playgroundMaxVariants)
	assert.Contains(t, out.String(), "the most a run can have")

	names := []string{}
	for _, v := range in.Variations {
		names = append(names, v.LabelName)
	}

	assert.Equal(t, []string{"Variant A", "Variant B", "Variant C", "Variant D", "Variant E"}, names)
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

func TestWizardOffersPastModelsWhenTheListIsBlocked(t *testing.T) {
	nrql := pastRunsFake(t, map[string]string{
		"run-3": `{"variations":[{"providerId":"P2","modelId":"claude-3","modelParams":[{"key":"temperature","value":"0.5"}]}]}`,
	})

	w, p, out := newWizard(t, &wizardGraph{typesBlocked: true}, []step{
		{"input", "Variant name", nil, nil},
		{"select", "Model provider", 0, nil}, // claude-prod (P2)
		{"select", "used with claude-prod before", 0, nil},
		{"multiline", "System prompt", "", nil},
		{"multiline", "User prompt", "hi", nil},
		{"confirm", "another variant", false, nil},
		{"confirm", "dataset", false, nil},
		{"confirm", "evaluators", false, nil},
	})
	w.nrql, w.userID = nrql, 7

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Equal(t, "claude-3", in.Variations[0].ModelID)
	assert.Equal(t, []playgroundRunKV{{"temperature", "0.5"}}, in.Variations[0].ModelParams, "the settings of that run are used")
	assert.Contains(t, out.String(), "full model list is not available")
}

func TestWizardPastModelsCanBeSkippedByTyping(t *testing.T) {
	nrql := pastRunsFake(t, map[string]string{
		"run-3": `{"variations":[{"providerId":"P2","modelId":"claude-3"}]}`,
	})

	w, _, _ := newWizard(t, &wizardGraph{typesBlocked: true}, []step{
		{"input", "Variant name", nil, nil},
		{"select", "Model provider", 0, nil},
		{"select", "used with claude-prod before", 1, nil}, // "Type a different model id"
		{"input", "Model id", "claude-4", nil},
		{"multiline", "System prompt", "", nil},
		{"multiline", "User prompt", "hi", nil},
		{"confirm", "another variant", false, nil},
		{"confirm", "dataset", false, nil},
		{"confirm", "evaluators", false, nil},
	})
	w.nrql, w.userID = nrql, 7

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "claude-4", in.Variations[0].ModelID)
}

func TestWizardPastModelsFailureFallsBackToTyping(t *testing.T) {
	w, _, out := newWizard(t, &wizardGraph{typesBlocked: true}, []step{
		{"input", "Variant name", nil, nil},
		{"select", "Model provider", 0, nil},
		{"input", "Model id", "gpt-4o", nil},
		{"multiline", "System prompt", "", nil},
		{"multiline", "User prompt", "hi", nil},
		{"confirm", "another variant", false, nil},
		{"confirm", "dataset", false, nil},
		{"confirm", "evaluators", false, nil},
	})
	w.userID = 7
	w.nrql = func(context.Context, string) ([]nrdb.NRDBResult, error) { return nil, errors.New("503") }

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "gpt-4o", in.Variations[0].ModelID)
	assert.Contains(t, out.String(), "could not be read")
}
