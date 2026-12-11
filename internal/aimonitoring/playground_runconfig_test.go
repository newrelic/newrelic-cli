//go:build unit

package aimonitoring

import (
	"errors"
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
