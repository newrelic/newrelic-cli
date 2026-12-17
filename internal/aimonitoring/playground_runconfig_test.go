//go:build unit

package aimonitoring

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var cfgProviders = []playgroundProvider{{ID: "P1", Name: "my-openai"}, {ID: "P2", Name: "claude-prod"}}
var cfgEvaluators = []playgroundEvaluator{
	{ID: "TOXICITY", Name: "Toxicity", Type: "managed"},
	{ID: "guid-1", Name: "Billing Judge", Type: "custom"},
	{ID: "guid-2", Name: "Dup", Type: "custom"},
	{ID: "guid-3", Name: "dup", Type: "custom"},
}

func goodConfig(t *testing.T) playgroundRunConfig {
	t.Helper()

	cfg, err := parsePlaygroundRunConfig([]byte(playgroundRunConfigExample))
	require.NoError(t, err)

	cfg.Evaluators = []string{"TOXICITY", "billing judge"}
	cfg.Variants[0].Model.Provider = "MY-OPENAI"

	return cfg
}

func TestTheExampleConfigIsValid(t *testing.T) {
	assert.True(t, isPlaygroundRunConfig([]byte(playgroundRunConfigExample)))

	in, err := buildPlaygroundRunInput(goodConfig(t), "f.json", cfgProviders, cfgEvaluators)
	require.NoError(t, err)

	v := in.Variations[0]
	assert.Equal(t, "P1", v.ProviderID, "the provider is found by name, ignoring case")
	assert.Equal(t, "gpt-4o", v.ModelID)
	assert.Equal(t, "Billing, strict", v.LabelName)
	assert.Equal(t, []playgroundRunKV{{"maxCompletionTokens", "1024"}, {"temperature", "0.2"}}, v.ModelParams, "numbers become text, sorted by name")
	assert.Equal(t, "SYSTEM", v.Messages[0].Role)
	assert.Equal(t, "USER", v.Messages[1].Role)
	assert.Equal(t, []string{"TOXICITY", "guid-1"}, in.Evaluators, "evaluators are sent by id")
	assert.Equal(t, []playgroundRunVariable{{"context", "Duplicate transactions are refundable."}, {"prompt", "I was double-billed on invoice #9021."}}, in.Inputs[0].Values)
	assert.Equal(t, "REFUND_APPROVED", in.Inputs[0].ExpectedOutput)
	assert.NoError(t, validatePlaygroundRunInput(normalizePlaygroundRunInput(in)), "the result passes the run input checks")
}

func problemsOf(t *testing.T, err error) []playgroundConfigProblem {
	t.Helper()

	var ce *playgroundConfigError
	require.True(t, errors.As(err, &ce), "got %v", err)

	return ce.Problems
}

func TestAllProblemsAreReportedAtOnce(t *testing.T) {
	cfg := goodConfig(t)
	cfg.Variants[0].Model.Provider = "my-opnai"
	cfg.Variants[0].Model.ID = ""
	cfg.Variants[0].Messages[1].Role = "bot"
	cfg.Inputs[0].Values = map[string]string{"prompt": "x"}
	cfg.Evaluators = []string{"Toxicty", "nothing-like-it"}

	_, err := buildPlaygroundRunInput(cfg, "run.json", cfgProviders, cfgEvaluators)
	problems := problemsOf(t, err)

	paths := []string{}
	for _, p := range problems {
		paths = append(paths, p.Path)
	}

	assert.ElementsMatch(t, []string{
		"variants[0].model.provider", "variants[0].model.id", "variants[0].messages[1].role",
		"variants[0].messages[1].content", "variants[0].messages", "evaluators[0]", "evaluators[1]",
	}, paths)

	text := err.Error()
	assert.Contains(t, text, "7 problems (run.json)")
	assert.Contains(t, text, `Did you mean "my-openai"?`)
	assert.Contains(t, text, `Did you mean "Toxicity"?`)
	assert.Contains(t, text, "uses {{context}} but inputs[0].values has no \"context\"")
	assert.Contains(t, text, "playground run --example")
}

func TestNoSuggestionWhenNothingIsClose(t *testing.T) {
	cfg := goodConfig(t)
	cfg.Evaluators = []string{"zzzzzzzzzzzz"}

	_, err := buildPlaygroundRunInput(cfg, "f", cfgProviders, cfgEvaluators)
	assert.NotContains(t, err.Error(), "Did you mean")
	assert.Contains(t, err.Error(), "playground evaluators")
}

func TestAmbiguousEvaluatorNameListsTheIds(t *testing.T) {
	cfg := goodConfig(t)
	cfg.Evaluators = []string{"dup"}

	_, err := buildPlaygroundRunInput(cfg, "f", cfgProviders, cfgEvaluators)
	assert.Contains(t, err.Error(), "matches 2 evaluators (ids: guid-2, guid-3)")

	cfg.Evaluators = []string{"guid-3"}
	in, err := buildPlaygroundRunInput(cfg, "f", cfgProviders, cfgEvaluators)
	require.NoError(t, err)
	assert.Equal(t, []string{"guid-3"}, in.Evaluators, "the id always works")
}

func TestSchemaVersionAndLimits(t *testing.T) {
	cfg := goodConfig(t)
	v := 2
	cfg.SchemaVersion = &v
	_, err := buildPlaygroundRunInput(cfg, "f", cfgProviders, cfgEvaluators)
	assert.Equal(t, "schemaVersion", problemsOf(t, err)[0].Path)

	cfg = goodConfig(t)
	cfg.Variants = nil
	_, err = buildPlaygroundRunInput(cfg, "f", cfgProviders, cfgEvaluators)
	assert.Contains(t, err.Error(), "needs at least one variant")
}

func TestPlaceholderWithNoInputs(t *testing.T) {
	cfg := goodConfig(t)
	cfg.Inputs = nil

	_, err := buildPlaygroundRunInput(cfg, "f", cfgProviders, cfgEvaluators)
	assert.Contains(t, err.Error(), "but the config has no inputs")
}

func TestManyProvidersAreShortened(t *testing.T) {
	many := []playgroundProvider{}
	for _, n := range strings.Split("a b c d e f g h", " ") {
		many = append(many, playgroundProvider{ID: n, Name: "prov-" + n})
	}

	cfg := goodConfig(t)
	cfg.Variants[0].Model.Provider = "missing"

	_, err := buildPlaygroundRunInput(cfg, "f", many, cfgEvaluators)
	assert.Contains(t, err.Error(), "You have 8 providers, the closest are:")
	assert.NotContains(t, err.Error(), "prov-h")
}

func TestParsePlaygroundRunConfig(t *testing.T) {
	assert.False(t, isPlaygroundRunConfig([]byte(`{"variations":[]}`)), "a plain run input has no schemaVersion")
	assert.False(t, isPlaygroundRunConfig([]byte("")))

	_, err := parsePlaygroundRunConfig([]byte(`{"schemaVersion":1,"varients":[]}`))
	assert.ErrorContains(t, err, "not valid", "a typo in a key is reported")

	y := "schemaVersion: 1\nvariants:\n- label: A\n  model: {provider: p, id: m}\n  params: {temperature: 0.5, n: 3}\n  messages:\n  - {role: user, content: hi}\n"
	assert.True(t, isPlaygroundRunConfig([]byte(y)))

	cfg, err := parsePlaygroundRunConfig([]byte(y))
	require.NoError(t, err)
	assert.Equal(t, "0.5", paramString(cfg.Variants[0].Params["temperature"]))
	assert.Equal(t, "3", paramString(cfg.Variants[0].Params["n"]))
}

func TestClosest(t *testing.T) {
	assert.Equal(t, "Toxicity", closest("toxicty", []string{"Toxicity", "Bias"}))
	assert.Equal(t, "", closest("qqqqqqqq", []string{"Toxicity", "Bias"}))
}

// ---------------------------------------------------------------------------
// Datasets in the run config, and the saved templates
// ---------------------------------------------------------------------------

func writeFile(t *testing.T, name, content string) string {
	t.Helper()

	p := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(p, []byte(content), 0o600))

	return p
}

func TestRunConfigWithADatasetFile(t *testing.T) {
	ds := writeFile(t, "ds.json", `{"datasetEntityGuid":"DS-1","datasetEntityVersion":"2","rows":["0","1"]}`)

	cfg := goodConfig(t)
	cfg.Inputs = nil
	cfg.DatasetFile = ds

	in, err := buildPlaygroundRunInput(cfg, "run.json", cfgProviders, cfgEvaluators)
	require.NoError(t, err, "the placeholders get their values from the dataset, so no inputs are needed")
	assert.Equal(t, &playgroundRunDataset{DatasetEntityGuid: "DS-1", DatasetEntityVersion: "2", Rows: []string{"0", "1"}}, in.Dataset)
	assert.NoError(t, validatePlaygroundRunInput(normalizePlaygroundRunInput(in)))
}

func TestRunConfigWithAnInlineDataset(t *testing.T) {
	cfg := goodConfig(t)
	cfg.Inputs = nil
	cfg.Dataset = &playgroundDatasetExample{DatasetEntityGuid: "DS-1", DatasetEntityVersion: "V-1", Rows: []string{"0"}}

	in, err := buildPlaygroundRunInput(cfg, "run.json", cfgProviders, cfgEvaluators)
	require.NoError(t, err)
	assert.Equal(t, "DS-1", in.Dataset.DatasetEntityGuid)
}

func TestRunConfigWithInputsAndADatasetIsRefused(t *testing.T) {
	cfg := goodConfig(t) // has inputs
	cfg.Dataset = &playgroundDatasetExample{DatasetEntityGuid: "DS-1", DatasetEntityVersion: "V-1", Rows: []string{"0"}}

	_, err := buildPlaygroundRunInput(cfg, "run.json", cfgProviders, cfgEvaluators)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "inputs: the config has both inputs and a dataset")
	assert.Contains(t, err.Error(), "ignore the dataset's rows")
}

func TestRunConfigDatasetProblemsAreListedWithTheRestAndTheFileName(t *testing.T) {
	ds := writeFile(t, "ds.json", string(playgroundDatasetExampleJSON()))

	cfg := goodConfig(t)
	cfg.Variants[0].Model.ID = ""
	cfg.DatasetFile = ds

	_, err := buildPlaygroundRunInput(cfg, "run.json", cfgProviders, cfgEvaluators)
	text := err.Error()

	assert.Contains(t, text, "variants[0].model.id: is required", "the run problems are listed too")
	assert.Contains(t, text, "datasetFile: "+ds+": datasetEntityGuid still has the example text")
	assert.Contains(t, text, "datasetFile: "+ds+": rows[0] still has the example text")
}

func TestRunConfigDatasetFileCannotBeRead(t *testing.T) {
	cfg := goodConfig(t)
	cfg.DatasetFile = "/nonexistent/ds.json"

	_, err := buildPlaygroundRunInput(cfg, "run.json", cfgProviders, cfgEvaluators)
	assert.Contains(t, err.Error(), "datasetFile: /nonexistent/ds.json: cannot be read")
}

func TestRunConfigDatasetAndDatasetFileTogether(t *testing.T) {
	cfg := goodConfig(t)
	cfg.Dataset = &playgroundDatasetExample{DatasetEntityGuid: "x", Rows: []string{"1"}}
	cfg.DatasetFile = "ds.json"

	_, err := buildPlaygroundRunInput(cfg, "run.json", cfgProviders, cfgEvaluators)
	assert.Contains(t, err.Error(), "dataset: use either dataset or datasetFile, not both")
}

func TestAnEmptyDatasetFileMeansNoDataset(t *testing.T) {
	cfg := goodConfig(t)
	assert.Equal(t, "", cfg.DatasetFile, "the template has an empty datasetFile")

	in, err := buildPlaygroundRunInput(cfg, "run.json", cfgProviders, cfgEvaluators)
	require.NoError(t, err)
	assert.Nil(t, in.Dataset)
}

func TestSavePlaygroundRunTemplate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my-run.json")

	got, next, err := savePlaygroundTemplate(path, false)
	require.NoError(t, err)
	assert.Equal(t, path, got)
	assert.Contains(t, next, "--file "+path+" --dry-run")

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, playgroundRunConfigExample, string(data))
	assert.True(t, isPlaygroundRunConfig(data), "the saved file is a run config")

	_, err = parsePlaygroundRunConfig(data)
	require.NoError(t, err, "the template can be read back, with its datasetFile entry")

	info, _ := os.Stat(path)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	_, _, err = savePlaygroundTemplate(path, false)
	assert.ErrorContains(t, err, "already exists", "a saved file is never overwritten")
}

func TestSavePlaygroundDatasetTemplate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ds.json")

	_, next, err := savePlaygroundTemplate(path, true)
	require.NoError(t, err)
	assert.Contains(t, next, `"datasetFile"`)

	_, problems := readPlaygroundDatasetFile(path)
	assert.NotEmpty(t, problems, "an unedited template is rejected")

	data, _ := os.ReadFile(path)
	assert.Contains(t, string(data), "<the dataset's entity id>")
	assert.NotContains(t, string(data), "\\u003c")
}

func TestTemplateDefaultNames(t *testing.T) {
	dir := t.TempDir()
	cwd, _ := os.Getwd()

	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	p, _, err := savePlaygroundTemplate("", false)
	require.NoError(t, err)
	assert.Equal(t, "playground-run.json", p)

	p, _, err = savePlaygroundTemplate("", true)
	require.NoError(t, err)
	assert.Equal(t, "playground-dataset.json", p)
}

func TestARunConfigMayHoldItsDatasetInYAML(t *testing.T) {
	y := "schemaVersion: 1\nvariants:\n- label: A\n  model: {provider: p, id: m}\n  messages:\n  - {role: user, content: hi}\ndataset:\n  datasetEntityGuid: DS\n  rows: [r1]\n"

	cfg, err := parsePlaygroundRunConfig([]byte(y))
	require.NoError(t, err)
	require.NotNil(t, cfg.Dataset)
	assert.Equal(t, "DS", cfg.Dataset.DatasetEntityGuid)
}

func TestSettingsLeftBlankOrNullAreNotSent(t *testing.T) {
	cfg := goodConfig(t)
	cfg.Variants[0].Params = map[string]interface{}{"temperature": nil, "topP": "", "stop": "  ", "n": 3.0, "seed": "abc", "flag": true}

	in, err := buildPlaygroundRunInput(cfg, "f", cfgProviders, cfgEvaluators)
	require.NoError(t, err)
	assert.Equal(t, []playgroundRunKV{{"flag", "true"}, {"n", "3"}, {"seed", "abc"}}, in.Variations[0].ModelParams,
		"null and blank settings are dropped, as the UI drops empty values; none is sent as <nil>")
}

func TestASettingThatIsAListOrAnObjectIsRefused(t *testing.T) {
	cfg := goodConfig(t)
	cfg.Variants[0].Params = map[string]interface{}{
		"stop":  []interface{}{"a", "b"},
		"extra": map[string]interface{}{"x": 1},
		"yaml":  map[interface{}]interface{}{"x": 1},
	}

	_, err := buildPlaygroundRunInput(cfg, "f", cfgProviders, cfgEvaluators)
	problems := problemsOf(t, err)
	assert.Len(t, problems, 3)

	for _, p := range problems {
		assert.Contains(t, p.Text, "must be a number, text or true or false")
	}
}

func TestSeveralProvidersWithTheSameNameAreNotGuessed(t *testing.T) {
	providers := append([]playgroundProvider{{ID: "P3", Name: "My-OpenAI"}}, cfgProviders...)
	cfg := goodConfig(t) // provider "MY-OPENAI"

	_, err := buildPlaygroundRunInput(cfg, "f", providers, cfgEvaluators)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `matches 2 providers (ids: P3, P1)`)

	cfg.Variants[0].Model.Provider = "P3"
	in, err := buildPlaygroundRunInput(cfg, "f", providers, cfgEvaluators)
	require.NoError(t, err, "the id picks one")
	assert.Equal(t, "P3", in.Variations[0].ProviderID)
}

func TestAnExactProviderNameBeatsOneThatDiffersOnlyInCase(t *testing.T) {
	providers := []playgroundProvider{{ID: "P1", Name: "OpenAI"}, {ID: "P2", Name: "OpenAi"}, {ID: "P3", Name: "openai"}}
	cfg := goodConfig(t)

	cfg.Variants[0].Model.Provider = "OpenAI"
	in, err := buildPlaygroundRunInput(cfg, "f", providers, cfgEvaluators)
	require.NoError(t, err, "one provider is named exactly OpenAI")
	assert.Equal(t, "P1", in.Variations[0].ProviderID)

	cfg.Variants[0].Model.Provider = "OPENAI"
	_, err = buildPlaygroundRunInput(cfg, "f", providers, cfgEvaluators)
	require.Error(t, err, "no exact name: three providers differ from it only in case")
	assert.Contains(t, err.Error(), "matches 3 providers (ids: P1, P2, P3)")

	cfg.Variants[0].Model.Provider = "Openai"
	_, err = buildPlaygroundRunInput(cfg, "f", []playgroundProvider{{ID: "P9", Name: "OPENAI"}}, cfgEvaluators)
	require.NoError(t, err, "a single provider that differs only in case is still found")
}

func TestAComingSoonEvaluatorIsRefusedInAConfig(t *testing.T) {
	cfg := goodConfig(t)
	cfg.Evaluators = []string{"faithfulness", "TOXICITY"}
	evals := append([]playgroundEvaluator{{ID: "FAITHFULNESS", Name: "Faithfulness", Type: "managed", Status: playgroundEvaluatorComingSoon}}, cfgEvaluators...)

	_, err := buildPlaygroundRunInput(cfg, "f", cfgProviders, evals)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `evaluator "faithfulness" is coming soon`)
}

func TestARelativeDatasetFileIsReadFromTheFolderOfTheRunFile(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ds.json"), []byte(`{"datasetEntityGuid":"G","datasetEntityVersion":"V","rows":["0"]}`), 0o600))

	cfg := goodConfig(t)
	cfg.Inputs = nil
	cfg.DatasetFile = "ds.json"

	in, err := buildPlaygroundRunInput(cfg, filepath.Join(dir, "run.json"), cfgProviders, cfgEvaluators)
	require.NoError(t, err, "found next to the run file, wherever the command is run from")
	assert.Equal(t, "G", in.Dataset.DatasetEntityGuid)

	_, err = buildPlaygroundRunInput(cfg, "-", cfgProviders, cfgEvaluators)
	require.Error(t, err, "with the run file on standard input there is no folder: the current one is used")
	assert.Contains(t, err.Error(), "cannot be read")
}
