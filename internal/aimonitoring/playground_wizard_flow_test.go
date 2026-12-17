//go:build unit

package aimonitoring

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Fake account datasets
// ---------------------------------------------------------------------------

type fakeDatasets struct {
	datasets []dataset
	versions map[string][]datasetVersion
	records  map[string][]playgroundDatasetRecord
	err      error
	limits   []int
}

func (f *fakeDatasets) Datasets() ([]dataset, error) { return f.datasets, f.err }

func (f *fakeDatasets) Versions(id string) ([]datasetVersion, error) {
	return append([]datasetVersion{}, f.versions[id]...), f.err
}

func (f *fakeDatasets) Records(datasetID, versionID string, limit int) ([]playgroundDatasetRecord, error) {
	f.limits = append(f.limits, limit)

	return f.records[datasetID+"|"+versionID], f.err
}

func intp(i int) *int       { return &i }
func int64p(i int64) *int64 { return &i }
func strp(s string) *string { return &s }

func defaultFakeDatasets() *fakeDatasets {
	v := func(id, ds string, n, records int, msg string) datasetVersion {
		out := datasetVersion{ID: id, AimDataset: ds, Version: n, RecordCount: intp(records)}
		if msg != "" {
			out.Message = strp(msg)
		}

		out.Metadata.UpdatedAt = int64p(1796947200000) // 2026-12-11

		return out
	}

	rec := func(in, exp string) playgroundDatasetRecord {
		return playgroundDatasetRecord{Input: in, Expected: exp, Values: map[string]string{"input": in, "expected": exp}}
	}

	return &fakeDatasets{
		datasets: []dataset{
			{ID: "D-REFUND", Name: "Refund Eval", Mode: "SINGLE_TURN", LatestVersion: 2, LatestVersionID: "V-REFUND-2", Variables: []string{"input", "expected"}},
			{ID: "D-CHAT", Name: "Chat bot", Mode: "MULTI_TURN", LatestVersion: 1, LatestVersionID: "V-CHAT-1"},
			{ID: "D-ALPHA", Name: "alpha text", Mode: "TEXT", LatestVersion: 1, LatestVersionID: "V-ALPHA-1"},
		},
		versions: map[string][]datasetVersion{
			"D-REFUND": {v("V-REFUND-1", "D-REFUND", 1, 5, ""), v("V-REFUND-2", "D-REFUND", 2, 7, "added edge cases")},
			"D-ALPHA":  {v("V-ALPHA-1", "D-ALPHA", 1, 2, "")},
		},
		records: map[string][]playgroundDatasetRecord{
			"D-REFUND|V-REFUND-2": {rec("How much is refundable?", "Full refund"), rec("Cancel my order", ""), rec("Late delivery", "Partial"),
				rec("Wrong item", "Exchange"), rec("Damaged", "Refund"), rec("Lost parcel", "Refund")},
			"D-REFUND|V-REFUND-1": {rec("old one", "")},
		},
	}
}

// usesInput is one variation whose prompt uses {{input}}, a variable of the test datasets.
var usesInput = []playgroundRunVariation{{Messages: []playgroundRunMessage{{"USER", "Answer: {{input}}"}}}}

// ---------------------------------------------------------------------------
// Steps used by many flows
// ---------------------------------------------------------------------------

func in(asks string, answer interface{}) step    { return step{"input", asks, answer, nil} }
func sel(asks string, answer interface{}) step   { return step{"select", asks, answer, nil} }
func conf(asks string, answer interface{}) step  { return step{"confirm", asks, answer, nil} }
func multi(asks string, answer interface{}) step { return step{"multiselect", asks, answer, nil} }
func cat(parts ...[]step) []step {
	var out []step
	for _, p := range parts {
		out = append(out, p...)
	}

	return out
}

// typedPrompts: the system and user prompt typed on one line each.
func prompts(system, user string) []step {
	return []step{in("System prompt", system), in("User prompt", user)}
}

// endOfRun: no more variants, no dataset, no evaluators.
var endOfRun = []step{conf("another variant", false), conf("dataset", false), conf("evaluators", false)}

// firstModel: variant name (default), the first provider (claude-prod, since they are listed by name)
// and the model gpt-4o from the model list.
func firstModel() []step {
	return []step{in("Variant name", nil), sel("Model provider", 0), sel("Model", 0)}
}

// ---------------------------------------------------------------------------
// The whole flow, with the model list
// ---------------------------------------------------------------------------

func TestWizardOneVariantWithAllTheDefaults(t *testing.T) {
	w, p, out := newWizard(t, &wizardGraph{}, cat(
		firstModel(),
		[]step{sel("Model settings", 1)}, // use all the defaults
		prompts("  be brief  ", "say hello"),
		endOfRun,
	))

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps, "every question was asked")

	v := in.Variations[0]
	assert.Equal(t, "Variant A", v.LabelName)
	assert.Equal(t, "P2", v.ProviderID, "the providers are listed by name: claude-prod first")
	assert.Equal(t, "gpt-4o", v.ModelID)
	assert.Equal(t, []playgroundRunKV{{"temperature", "1"}, {"maxCompletionTokens", "4096"}, {"reasoningEffort", "medium"}}, v.ModelParams,
		"the default of each setting; stop has no default and is not required, so it is left out")
	assert.Equal(t, []playgroundRunMessage{{"SYSTEM", "be brief"}, {"USER", "say hello"}}, v.Messages)
	assert.Contains(t, out.String(), "Settings of gpt-4o: 4 available")
	assert.NoError(t, validatePlaygroundRunInput(normalizePlaygroundRunInput(in)))
}

func TestWizardGoThroughEachSetting(t *testing.T) {
	w, p, out := newWizard(t, &wizardGraph{}, cat(
		firstModel(),
		[]step{
			sel("Model settings", 0), // go through each
			sel("Temperature", 1),    // edit it
			in("Temperature (0 to 2)", "0.2"),
			sel("Max completion tokens", 0), // use the default
			sel("Reasoning effort", 1),      // edit it
			sel("Reasoning effort", 2),      // high
			sel("Stop sequence", 1),         // edit it
			in("Stop sequence", "END"),
		},
		prompts("", "hi"),
		endOfRun,
	))

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Equal(t, []playgroundRunKV{{"temperature", "0.2"}, {"maxCompletionTokens", "4096"}, {"reasoningEffort", "high"}, {"stop", "END"}}, in.Variations[0].ModelParams)

	text := out.String()
	assert.Contains(t, text, "Temperature (temperature)")
	assert.Contains(t, text, "Randomness", "the description is shown")
	assert.Contains(t, text, "allowed: 0 to 2")
	assert.Contains(t, text, "allowed: 1 to 16384")
	assert.Contains(t, text, "allowed: one of low, medium, high")
}

func TestWizardShowsTheDefaultAndTheRangeInTheChoices(t *testing.T) {
	g := &wizardGraph{}
	w, _, _ := newWizard(t, g, nil)

	var seen []string

	w.prompt = &capturePrompter{onSelect: func(msg string, options []string) int {
		if msg == "Temperature" {
			seen = options
		}

		return 0
	}}

	p := playgroundModelParameter{Key: "temperature", Name: "Temperature", Type: "FLOAT", DefaultValue: "1", MinValue: f64(0), MaxValue: f64(2)}
	val, err := w.askParameter(p, false)
	require.NoError(t, err)
	assert.Equal(t, "1", val)
	assert.Equal(t, []string{"Use the default (1)", "Edit it (0 to 2)"}, seen)
}

func f64(f float64) *float64 { return &f }

func TestWizardSecondVariantReusesTheModelButAsksTheSettingsAgain(t *testing.T) {
	w, p, _ := newWizard(t, &wizardGraph{}, cat(
		firstModel(),
		[]step{sel("Model settings", 1)},
		prompts("sys one", "user one"),
		[]step{conf("another variant", true)},

		[]step{
			in("Variant name", nil),
			sel("Model", 0),          // reuse the model of the first variant
			sel("Model settings", 0), // the settings are asked again: go through each
			sel("Temperature", 1), in("Temperature (0 to 2)", "1.5"),
			sel("Max completion tokens", 0),
			sel("Reasoning effort", 0),
			sel("Stop sequence", 0),
			sel("System prompt", 0), // reuse
			sel("User prompt", 1),   // type a new one
			in("User prompt", "user two"),
		},
		endOfRun,
	))

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	require.Len(t, in.Variations, 2)

	a, b := in.Variations[0], in.Variations[1]
	assert.Equal(t, a.ProviderID, b.ProviderID)
	assert.Equal(t, a.ModelID, b.ModelID)
	assert.Equal(t, "Variant B", b.LabelName)
	assert.Equal(t, "1", a.ModelParams[0].Value)
	assert.Equal(t, "1.5", b.ModelParams[0].Value, "the second variant has its own temperature")
	assert.Equal(t, "sys one", b.Messages[0].Content)
	assert.Equal(t, "user two", b.Messages[1].Content)
}

func TestWizardStopsAskingAtFiveVariants(t *testing.T) {
	steps := cat(firstModel(), []step{sel("Model settings", 1)}, prompts("", "hi"), []step{conf("another variant", true)})

	for i := 2; i <= 5; i++ {
		steps = append(steps, in("Variant name", nil), sel("Model", 0), sel("Model settings", 1), in("User prompt", nil))

		// system prompt: the first one was empty, so there is nothing to reuse
		steps = append(steps[:len(steps)-1], in("System prompt", ""), sel("User prompt", 0))

		if i < 5 {
			steps = append(steps, conf("another variant", true))
		}
	}

	steps = append(steps, conf("dataset", false), conf("evaluators", false))

	w, p, out := newWizard(t, &wizardGraph{}, steps)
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

// ---------------------------------------------------------------------------
// When the model list or the settings cannot be read
// ---------------------------------------------------------------------------

func TestWizardWithoutTheModelListAsksForTheModelAndSendsNoInventedSettings(t *testing.T) {
	for name, g := range map[string]*wizardGraph{
		"provider type unreadable": {typesBlocked: true},
		"model list unreadable":    {modelsBlocked: true},
	} {
		t.Run(name, func(t *testing.T) {
			w, p, out := newWizard(t, g, []step{
				in("Variant name", nil),
				sel("Model provider", 0),
				in("Model id", "gpt-4o"),
				sel("Model settings", 0), // the provider's defaults: send no settings
				in("System prompt", ""),
				in("User prompt", "hi"),
				conf("another variant", false), conf("dataset", false), conf("evaluators", false),
			})

			in, err := w.run(context.Background())
			require.NoError(t, err)
			assert.Empty(t, p.steps)

			v := in.Variations[0]
			assert.Equal(t, "gpt-4o", v.ModelID)
			assert.Equal(t, []playgroundRunMessage{{"USER", "hi"}}, v.Messages, "an empty system prompt is left out")
			assert.Empty(t, v.ModelParams, "no settings are made up: a guessed limit could be above what the model accepts")
			assert.Contains(t, out.String(), "the provider's own defaults are used")
		})
	}
}

func TestWizardSettingsCanBeAddedByName(t *testing.T) {
	w, p, _ := newWizard(t, &wizardGraph{modelsBlocked: true}, []step{
		in("Variant name", nil),
		sel("Model provider", 0),
		in("Model id", "gpt-4o"),
		sel("Model settings", 1), // add settings
		in("Setting name", "temperature"), in("Value of temperature", "0.3"),
		in("Setting name", " maxCompletionTokens "), in("Value of maxCompletionTokens", " 2048 "),
		in("Setting name", ""), // finished
		in("System prompt", ""), in("User prompt", "hi"),
		conf("another variant", false), conf("dataset", false), conf("evaluators", false),
	})

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Equal(t, []playgroundRunKV{{"temperature", "0.3"}, {"maxCompletionTokens", "2048"}}, in.Variations[0].ModelParams)
}

func TestWizardKnownSettingsOfAnEarlierRunCanBeEdited(t *testing.T) {
	nrql := pastRunsFake(t, map[string]string{
		"run-3": `{"variations":[{"providerId":"P2","modelId":"claude-3","modelParams":[{"key":"temperature","value":"0.5"},{"key":"topP","value":"0.9"}]}]}`,
	})

	w, p, _ := newWizard(t, &wizardGraph{typesBlocked: true}, []step{
		in("Variant name", nil),
		sel("Model provider", 0),
		sel("used with claude-prod before", 0),
		sel("Model settings", 1), // edit them
		in("temperature (now 0.5)", "0.7"),
		in("topP (now 0.9)", "1"),
		in("System prompt", ""), in("User prompt", "hi"),
		conf("another variant", false), conf("dataset", false), conf("evaluators", false),
	})
	w.nrql, w.userID = nrql, 7

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Equal(t, []playgroundRunKV{{"temperature", "0.7"}, {"topP", "1"}}, in.Variations[0].ModelParams)
}

func TestWizardNoSettingsStaysEmptyWhenTheUserAddsNone(t *testing.T) {
	w, _, _ := newWizard(t, &wizardGraph{modelsBlocked: true}, nil)
	w.prompt = &scriptedPrompter{t: t, steps: []step{sel("Model settings", 1), in("Setting name", "")}}

	v := &playgroundWizardVariant{modelID: "m"}
	require.NoError(t, w.askParameters(v))
	assert.Empty(t, v.modelParams)
}

func TestWizardOffersPastModelsAndTheirSettings(t *testing.T) {
	nrql := pastRunsFake(t, map[string]string{
		"run-3": `{"variations":[{"providerId":"P2","modelId":"claude-3","modelParams":[{"key":"temperature","value":"0.5"}]}]}`,
	})

	w, p, out := newWizard(t, &wizardGraph{typesBlocked: true}, []step{
		in("Variant name", nil),
		sel("Model provider", 0), // claude-prod (P2)
		sel("used with claude-prod before", 0),
		sel("Model settings", 0), // use these values
		in("System prompt", ""), in("User prompt", "hi"),
		conf("another variant", false), conf("dataset", false), conf("evaluators", false),
	})
	w.nrql, w.userID = nrql, 7

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Equal(t, "claude-3", in.Variations[0].ModelID)
	assert.Equal(t, []playgroundRunKV{{"temperature", "0.5"}}, in.Variations[0].ModelParams, "the settings of that earlier run")
	assert.Contains(t, out.String(), "full model list is not available")
}

func TestWizardPastModelsCanBeSkippedByTyping(t *testing.T) {
	nrql := pastRunsFake(t, map[string]string{"run-3": `{"variations":[{"providerId":"P2","modelId":"claude-3"}]}`})

	w, _, _ := newWizard(t, &wizardGraph{typesBlocked: true}, []step{
		in("Variant name", nil),
		sel("Model provider", 0),
		sel("used with claude-prod before", 1), // "Type a different model id"
		in("Model id", "claude-4"),
		sel("Model settings", 0),
		in("System prompt", ""), in("User prompt", "hi"),
		conf("another variant", false), conf("dataset", false), conf("evaluators", false),
	})
	w.nrql, w.userID = nrql, 7

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "claude-4", in.Variations[0].ModelID)
}

func TestWizardPastModelsFailureFallsBackToTyping(t *testing.T) {
	w, _, out := newWizard(t, &wizardGraph{typesBlocked: true}, []step{
		in("Variant name", nil),
		sel("Model provider", 0),
		in("Model id", "gpt-4o"),
		sel("Model settings", 0),
		in("System prompt", ""), in("User prompt", "hi"),
		conf("another variant", false), conf("dataset", false), conf("evaluators", false),
	})
	w.userID = 7
	w.nrql = func(context.Context, string) ([]nrdb.NRDBResult, error) { return nil, errors.New("503") }

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "gpt-4o", in.Variations[0].ModelID)
	assert.Contains(t, out.String(), "could not be read")
}

// ---------------------------------------------------------------------------
// Placeholders
// ---------------------------------------------------------------------------

func TestWizardPlaceholdersAskForValues(t *testing.T) {
	w, p, _ := newWizard(t, &wizardGraph{}, cat(
		firstModel(),
		[]step{sel("Model settings", 1)},
		prompts("", "Hi {{name}}, about {{topic}} and {{name}}"),
		[]step{conf("another variant", false), conf("dataset", false), in("{{name}}", "Bob"), in("{{topic}}", "billing"), conf("Add another input", false), conf("evaluators", false)},
	))

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps, "each placeholder is asked for once")
	assert.Equal(t, []playgroundRunInputRow{{InputID: "input_1", Values: []playgroundRunVariable{{"name", "Bob"}, {"topic", "billing"}}}}, in.Inputs)
	assert.NoError(t, validatePlaygroundRunInput(normalizePlaygroundRunInput(in)))
}

// ---------------------------------------------------------------------------
// The prompt input: one line, @editor, @file:
// ---------------------------------------------------------------------------

func promptWizard(t *testing.T, steps []step) (*playgroundWizard, *scriptedPrompter, *bytes.Buffer) {
	t.Helper()

	return newWizard(t, &wizardGraph{}, steps)
}

func TestAPromptWithOneBracketPairGetsANote(t *testing.T) {
	cases := map[string]bool{
		"Say hello to {name}":       true,
		"{name} first":              true,
		"order {order-id} and more": true,
		"Say hello to {{name}}":     false,
		"three {{{name}}} brackets": false,
		`json {"a": 1} is fine`:     false,
		"empty {} braces":           false,
		"nothing here":              false,
		"set {a b} with a space":    false,
	}

	for text, want := range cases {
		w, _, out := promptWizard(t, []step{in("User prompt", text)})

		_, err := w.askPrompt("User prompt", "user prompt", "", true)
		require.NoError(t, err)

		got := strings.Contains(out.String(), "one pair of curly brackets")
		assert.Equal(t, want, got, "%q", text)
	}

	w, _, out := promptWizard(t, []step{in("User prompt", "Hello {customer_message}")})
	_, err := w.askPrompt("User prompt", "user prompt", "", true)
	require.NoError(t, err)
	assert.Contains(t, out.String(), "To fill in a value, write {{customer_message}}.")
}

func TestTheQuestionsExplainThePlaceholderFormatOnce(t *testing.T) {
	w, _, out := newWizard(t, &wizardGraph{}, cat(
		firstModel(),
		[]step{sel("Model settings", 1)},
		prompts("", "hi"),
		[]step{conf("another variant", true)},
		[]step{in("Variant name", nil), sel("Model", 0), sel("Model settings", 1), in("System prompt", ""), sel("User prompt", 0), conf("another variant", false), conf("dataset", false), conf("evaluators", false)},
	))

	_, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 1, strings.Count(out.String(), "Tip: to put a value into a prompt, write it as {{name}}"), "shown once, before the first variant's prompts")
	assert.Contains(t, out.String(), "{name}, is plain text")
}

func TestPromptIsOneLineFinishedWithEnter(t *testing.T) {
	w, p, _ := promptWizard(t, []step{in("User prompt", "  say hello  ")})

	got, err := w.askPrompt("User prompt", "user prompt", "", true)
	require.NoError(t, err)
	assert.Equal(t, "say hello", got)
	assert.Empty(t, p.steps, "a single question: no second Enter is needed")
}

func TestPromptHintNamesTheOtherWaysToEnterIt(t *testing.T) {
	w, p, _ := promptWizard(t, []step{in("Enter to finish; @editor for a long prompt; @file:PATH to read a file", "x")})

	_, err := w.askPrompt("User prompt", "user prompt", "", true)
	require.NoError(t, err)
	assert.Empty(t, p.steps)
}

func TestPromptEditorForALongPrompt(t *testing.T) {
	w, p, _ := promptWizard(t, []step{
		in("System prompt", "@editor"),
		{"editor", "Write the system prompt", func(text string) string {
			assert.Empty(t, text, "the editor starts empty")

			return "line one\nline two\n"
		}, nil},
	})

	got, err := w.askPrompt("System prompt", "system prompt", "", false)
	require.NoError(t, err)
	assert.Equal(t, "line one\nline two", got, "the lines are kept")
	assert.Empty(t, p.steps)
}

func TestPromptFromAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.txt")
	require.NoError(t, os.WriteFile(path, []byte("from a file\nsecond line\n"), 0o600))

	w, _, _ := promptWizard(t, []step{in("User prompt", "@file:"+path)})

	got, err := w.askPrompt("User prompt", "user prompt", "", true)
	require.NoError(t, err)
	assert.Equal(t, "from a file\nsecond line", got)
}

func TestPromptFileWrittenWithoutAPathAsksForIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.txt")
	require.NoError(t, os.WriteFile(path, []byte("asked for the path\n"), 0o600))

	for _, typed := range []string{"@file", "@FILE", "@file:", "  @file  "} {
		w, p, _ := promptWizard(t, []step{in("User prompt", typed), in("File to read the user prompt from", path)})

		got, err := w.askPrompt("User prompt", "user prompt", "", true)
		require.NoError(t, err, typed)
		assert.Equal(t, "asked for the path", got, typed)
		assert.Empty(t, p.steps, typed)
	}
}

func TestPromptFileWithASpaceInsteadOfAColon(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.txt")
	require.NoError(t, os.WriteFile(path, []byte("space form"), 0o600))

	w, p, _ := promptWizard(t, []step{in("User prompt", "@file "+path)})

	got, err := w.askPrompt("User prompt", "user prompt", "", true)
	require.NoError(t, err)
	assert.Equal(t, "space form", got)
	assert.Empty(t, p.steps, "no second question: the path was given")
}

func TestTextThatOnlyStartsWithFileIsStillAPrompt(t *testing.T) {
	for _, text := range []string{"@filename is wrong", "file a report", "@files"} {
		assert.False(t, isFilePromptRequest(text), text)
	}

	assert.Equal(t, "/tmp/a b.txt", promptFilePath("@file:/tmp/a b.txt"))
	assert.Equal(t, "", promptFilePath("@file"))
}

func TestPromptFileThatCannotBeReadAsksAgain(t *testing.T) {
	w, p, out := promptWizard(t, []step{in("User prompt", "@file:/nonexistent/p.txt"), in("User prompt", "typed instead")})

	got, err := w.askPrompt("User prompt", "user prompt", "", true)
	require.NoError(t, err)
	assert.Equal(t, "typed instead", got)
	assert.Empty(t, p.steps)
	assert.Contains(t, out.String(), "could not be read")
}

func TestPromptRulesAndOptionalSystemPrompt(t *testing.T) {
	w, p, out := promptWizard(t, []step{in("User prompt", "   "), in("User prompt", "ok")})
	got, err := w.askPrompt("User prompt", "user prompt", "", true)
	require.NoError(t, err)
	assert.Equal(t, "ok", got)
	assert.Empty(t, p.steps)
	assert.Contains(t, out.String(), "cannot be empty")

	w, _, _ = promptWizard(t, []step{in("System prompt", "")})
	got, err = w.askPrompt("System prompt", "system prompt", "", false)
	require.NoError(t, err)
	assert.Empty(t, got, "Enter alone skips the optional system prompt")

	w, _, out = promptWizard(t, []step{in("User prompt", strings.Repeat("x", playgroundMaxBlockChars+1)), in("User prompt", "short")})
	got, err = w.askPrompt("User prompt", "user prompt", "", true)
	require.NoError(t, err)
	assert.Equal(t, "short", got)
	assert.Contains(t, out.String(), "longer than 40000")
}

func TestAPromptOverTheLimitIsRefusedWhicheverWayItIsGiven(t *testing.T) {
	over := strings.Repeat("a", playgroundMaxBlockChars+1)
	exact := strings.Repeat("b", playgroundMaxBlockChars)

	path := filepath.Join(t.TempDir(), "long.txt")
	require.NoError(t, os.WriteFile(path, []byte(over), 0o600))

	okPath := filepath.Join(t.TempDir(), "exact.txt")
	require.NoError(t, os.WriteFile(okPath, []byte(exact), 0o600))

	t.Run("from a file", func(t *testing.T) {
		w, p, out := promptWizard(t, []step{in("User prompt", "@file:"+path), in("User prompt", "short")})

		got, err := w.askPrompt("User prompt", "user prompt", "", true)
		require.NoError(t, err)
		assert.Equal(t, "short", got, "asked again after the refusal")
		assert.Empty(t, p.steps)
		assert.Contains(t, out.String(), "The user prompt is longer than 40000 characters.")
	})

	t.Run("from the editor", func(t *testing.T) {
		w, _, out := promptWizard(t, []step{in("System prompt", "@editor"), {"editor", "Write the system prompt", over, nil}, in("System prompt", "short")})

		got, err := w.askPrompt("System prompt", "system prompt", "", false)
		require.NoError(t, err)
		assert.Equal(t, "short", got)
		assert.Contains(t, out.String(), "The system prompt is longer than 40000 characters.")
	})

	t.Run("exactly 40000 is allowed, from a file or the editor", func(t *testing.T) {
		w, _, out := promptWizard(t, []step{in("User prompt", "@file:"+okPath)})
		got, err := w.askPrompt("User prompt", "user prompt", "", true)
		require.NoError(t, err)
		assert.Equal(t, exact, got)
		assert.NotContains(t, out.String(), "longer than")

		w, _, _ = promptWizard(t, []step{in("User prompt", "@editor"), {"editor", "Write the user prompt", exact, nil}})
		got, err = w.askPrompt("User prompt", "user prompt", "", true)
		require.NoError(t, err)
		assert.Equal(t, exact, got)
	})

	t.Run("counted in UTF-16 units, like the service", func(t *testing.T) {
		emoji := strings.Repeat("😀", playgroundMaxBlockChars/2+1) // 20,001 emoji = 40,002 units
		w, _, out := promptWizard(t, []step{in("User prompt", emoji), in("User prompt", "short")})

		_, err := w.askPrompt("User prompt", "user prompt", "", true)
		require.NoError(t, err)
		assert.Contains(t, out.String(), "longer than 40000 characters")
	})
}

func TestPromptEditorCancelled(t *testing.T) {
	w, _, _ := promptWizard(t, []step{in("User prompt", "@editor"), {"editor", "Write the user prompt", errPlaygroundWizardCancelled, nil}})

	_, err := w.askPrompt("User prompt", "user prompt", "", true)
	assert.ErrorIs(t, err, errPlaygroundWizardCancelled)
}

// ---------------------------------------------------------------------------
// The dataset step: dataset, version, records, as in the UI
// ---------------------------------------------------------------------------

func TestDatasetDeclined(t *testing.T) {
	w, _, _ := promptWizard(t, []step{conf("use a dataset", false)})

	ds, _, _, err := w.askDataset(usesInput)
	require.NoError(t, err)
	assert.Nil(t, ds)
}

func TestDatasetPickedFromTheAccount(t *testing.T) {
	fake := defaultFakeDatasets()

	var offered, versions, rows []string

	w, _, out := promptWizard(t, nil)
	w.datasets = fake
	w.prompt = &capturePrompter{
		confirm: true,
		onSelect: func(msg string, options []string) int {
			switch {
			case strings.HasPrefix(msg, "Dataset"):
				offered = options

				return 1 // Refund Eval (alpha text is first)
			case strings.HasPrefix(msg, "Version"):
				versions = options

				return 0
			}

			return 0
		},
		onMulti: func(options []string) []int { rows = options; return []int{0, 2} },
	}

	ds, _, _, err := w.askDataset(usesInput)
	require.NoError(t, err)

	assert.Equal(t, []string{"alpha text · v1", "Refund Eval · v2 · input, expected"}, offered, "sorted by name; the multi-turn dataset is not offered")
	require.Len(t, versions, 2)
	assert.Equal(t, "v2 · 7 records · Latest · updated Dec 11, 2026 · added edge cases", versions[0], "newest first, the latest marked")
	assert.Equal(t, "v1 · 5 records · updated Dec 11, 2026", versions[1])
	assert.Equal(t, "#0  How much is refundable?  →  expected: Full refund", rows[0], "rows are numbered by position, from 0")
	assert.Equal(t, "#1  Cancel my order", rows[1], "no expected text, none shown")

	assert.Equal(t, &playgroundRunDataset{DatasetEntityGuid: "D-REFUND", DatasetEntityVersion: "V-REFUND-2", Rows: []string{"0", "2"}}, ds,
		"the positions 0 and 2 are sent: the service reads rows as 0-based positions in the version")
	assert.Equal(t, []int{playgroundDatasetRecordsShown}, fake.limits)
	assert.Contains(t, out.String(), "Showing the first 6 of 7 records", "the list is shorter than the version's record count")
}

// pickSteps are the questions up to the rows of the first dataset: Refund Eval, its newest version, rows 0 and 1.
func pickSteps() []step {
	return []step{conf("use a dataset", true), sel("Dataset", 1), sel("Version of", 0), multi("Records to run", []int{0, 1})}
}

func promptOf(text string) []playgroundRunVariation {
	return []playgroundRunVariation{{Messages: []playgroundRunMessage{{"USER", text}}}}
}

func TestDatasetWithNoPlaceholderAtAllAsksWhetherToKeepIt(t *testing.T) {
	t.Run("continue without the dataset, as the playground does", func(t *testing.T) {
		w, p, out := promptWizard(t, append(pickSteps(), sel("What do you want to do", 3)))

		ds, inputs, _, err := w.askDataset(promptOf("say hello"))
		require.NoError(t, err)
		assert.Nil(t, ds)
		assert.Empty(t, inputs)
		assert.Empty(t, p.steps)
		assert.Contains(t, out.String(), "None of your prompts uses a column of this dataset")
		assert.Contains(t, out.String(), "The dataset has: expected, input.")
		assert.Contains(t, out.String(), "for example {{expected}}")
		assert.Contains(t, out.String(), "without the dataset")
	})

	t.Run("kept anyway", func(t *testing.T) {
		w, _, _ := promptWizard(t, append(pickSteps(), sel("What do you want to do", 2)))

		ds, _, _, err := w.askDataset(promptOf("say hello"))
		require.NoError(t, err)
		require.NotNil(t, ds)
		assert.Equal(t, []string{"0", "1"}, ds.Rows)
	})
}

func TestDatasetPlaceholdersThatMatchAskNothing(t *testing.T) {
	w, p, out := promptWizard(t, pickSteps())

	ds, inputs, vars, err := w.askDataset(promptOf("Is {{expected}} right for {{input}}?"))
	require.NoError(t, err)
	require.NotNil(t, ds)
	assert.Empty(t, inputs)
	assert.Equal(t, "Is {{expected}} right for {{input}}?", vars[0].Messages[0].Content)
	assert.Empty(t, p.steps)
	assert.NotContains(t, out.String(), "is not a column")
}

func TestDatasetAPlaceholderTheDatasetLacksCanBeReplacedByAColumn(t *testing.T) {
	w, p, out := promptWizard(t, append(pickSteps(),
		sel("What should {{question}} be?", 0),
		sel("Which column replaces {{question}}", 1), // the columns are expected, input
	))

	in := promptOf("Q: {{question}}. Again: {{question}}. Fine: {{input}}")
	ds, inputs, vars, err := w.askDataset(in)
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	require.NotNil(t, ds, "the dataset is still referenced")
	assert.Empty(t, inputs)
	assert.Equal(t, "Q: {{input}}. Again: {{input}}. Fine: {{input}}", vars[0].Messages[0].Content, "every copy is replaced")
	assert.Contains(t, out.String(), "{{question}} is not a column of this dataset. Its columns are: expected, input.")
	assert.Equal(t, "Q: {{question}}. Again: {{question}}. Fine: {{input}}", in[0].Messages[0].Content, "the original prompts are not modified")
}

func TestDatasetAPlaceholderTheDatasetLacksCanBeGivenAValue(t *testing.T) {
	w, p, out := promptWizard(t, append(pickSteps(),
		sel("What should {{tone}} be?", 1), // type a value
		in("Value for {{tone}}", "formal"),
	))

	ds, inputs, _, err := w.askDataset(promptOf("Answer {{input}} in a {{tone}} tone"))
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Nil(t, ds, "the dataset is not referenced: the rows carry the values, as the playground page does")
	require.Len(t, inputs, 2, "one input for each chosen row")

	assert.Equal(t, "0", inputs[0].InputID, "the row position, so results name the row the same way")
	assert.Equal(t, []playgroundRunVariable{{"input", "How much is refundable?"}, {"tone", "formal"}}, inputs[0].Values)
	assert.Equal(t, "1", inputs[1].InputID)
	assert.Equal(t, []playgroundRunVariable{{"input", "Cancel my order"}, {"tone", "formal"}}, inputs[1].Values)
	assert.Contains(t, out.String(), "the dataset itself is not referenced")

	run := playgroundRunInput{Variations: promptOf("Answer {{input}} in a {{tone}} tone"), Inputs: inputs}
	run.Variations[0].VariationID, run.Variations[0].ProviderID, run.Variations[0].ModelID = "v", "p", "m"
	assert.NoError(t, validatePlaygroundRunInput(normalizePlaygroundRunInput(run)), "the result is a run the checks accept")
}

func TestDatasetColumnsTheMessagesDoNotUseAreNotSentAsInputs(t *testing.T) {
	w, _, _ := promptWizard(t, append(pickSteps(), sel("What should {{tone}} be?", 1), in("Value for {{tone}}", "formal")))

	_, inputs, _, err := w.askDataset(promptOf("Answer in a {{tone}} tone: {{input}}"))
	require.NoError(t, err)

	for _, row := range inputs {
		names := []string{}
		for _, v := range row.Values {
			names = append(names, v.Name)
		}

		assert.NotContains(t, names, "expected", "only the names a prompt uses, like the playground page")
	}
}

func TestDatasetAPlaceholderCanBeLeftAsPlainText(t *testing.T) {
	w, _, _ := promptWizard(t, append(pickSteps(), sel("What should {{note}} be?", 2)))

	ds, inputs, vars, err := w.askDataset(promptOf("{{input}} {{note}}"))
	require.NoError(t, err)
	require.NotNil(t, ds)
	assert.Empty(t, inputs)
	assert.Equal(t, "{{input}} {{note}}", vars[0].Messages[0].Content)
}

func TestDatasetEveryUnmatchedNameIsAskedInOrder(t *testing.T) {
	w, p, _ := promptWizard(t, append(pickSteps(),
		sel("What should {{alpha}} be?", 1), in("Value for {{alpha}}", "A"),
		sel("What should {{beta}} be?", 0), sel("Which column replaces {{beta}}", 1),
		sel("What should {{gamma}} be?", 2),
	))

	_, inputs, vars, err := w.askDataset(promptOf("{{gamma}} {{beta}} {{alpha}}"))
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Equal(t, "{{gamma}} {{input}} {{alpha}}", vars[0].Messages[0].Content)
	assert.Len(t, inputs, 2, "a typed value was given, so the rows are sent as inputs")
}

func TestDatasetWhenNothingFromTheDatasetIsLeftItAsksAgain(t *testing.T) {
	w, p, _ := promptWizard(t, append(pickSteps(), sel("What should {{note}} be?", 2), sel("What do you want to do", 3)))

	ds, inputs, _, err := w.askDataset(promptOf("only {{note}}"))
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Nil(t, ds)
	assert.Empty(t, inputs)
}

func TestDatasetWarningIsSkippedWhenTheColumnsAreUnknown(t *testing.T) {
	fake := defaultFakeDatasets()
	fake.datasets = []dataset{{ID: "D-X", Name: "x", Mode: "SINGLE_TURN", LatestVersion: 1, LatestVersionID: "V-X"}}
	fake.versions = map[string][]datasetVersion{"D-X": {{ID: "V-X", AimDataset: "D-X", Version: 1}}}
	fake.records = map[string][]playgroundDatasetRecord{"D-X|V-X": {{Input: "a"}}}

	w, _, out := promptWizard(t, []step{conf("use a dataset", true), sel("Dataset", 0), sel("Version of", 0), multi("Records to run", []int{0})})
	w.datasets = fake

	ds, _, _, err := w.askDataset(promptOf("no placeholder"))
	require.NoError(t, err)
	require.NotNil(t, ds)
	assert.NotContains(t, out.String(), "None of your prompts")
	assert.NotContains(t, out.String(), "is not a column")
}

func TestDatasetVariableNames(t *testing.T) {
	assert.Equal(t, []string{"input"}, datasetVariableNames(dataset{Mode: "TEXT"}))
	assert.Equal(t, []string{"a", "b"}, datasetVariableNames(dataset{Mode: "SINGLE_TURN", Variables: []string{"a", "b"}}))
	assert.Empty(t, datasetVariableNames(dataset{Mode: "SINGLE_TURN"}))
}

func TestRecordValuesFollowTheServicesMapping(t *testing.T) {
	turn := func(m map[string]interface{}) []interface{} { return []interface{}{m} }

	assert.Equal(t, map[string]string{"input": "plain text"}, recordValues("plain text"), "a text record fills {{input}}")
	assert.Equal(t,
		map[string]string{"customer_message": "hi", "days_since_purchase": "20", "order_amount": "49.5", "vip": "true"},
		recordValues(turn(map[string]interface{}{"customer_message": "hi", "days_since_purchase": 20.0, "order_amount": 49.5, "vip": true, "gone": nil})),
		"one turn gives a variable per column, text as it is, other values as JSON, null left out")
	assert.Equal(t, map[string]string{"input": "42"}, recordValues([]interface{}{42.0}), "a turn that is not an object of columns is {{input}}")
	assert.Equal(t, map[string]string{"conversation": "User: hello\n\nAssistant: hi"},
		recordValues([]interface{}{map[string]interface{}{"role": "user", "content": "hello"}, map[string]interface{}{"role": "assistant", "content": "hi"}}))
	assert.Empty(t, recordValues(nil))
	assert.Empty(t, recordValues([]interface{}{}))
	assert.Empty(t, recordValues(map[string]interface{}{"a": "b"}), "an object that is not a list of turns fills nothing")
}

func TestRenameVariablesLeavesTheOriginalAlone(t *testing.T) {
	in := promptOf("{{a}} {{b}}")
	out := renameVariables(in, map[string]string{"a": "x"})

	assert.Equal(t, "{{x}} {{b}}", out[0].Messages[0].Content)
	assert.Equal(t, "{{a}} {{b}}", in[0].Messages[0].Content)
	assert.Equal(t, in, renameVariables(in, nil))
}

func TestDatasetAnOlderVersionCanBePinned(t *testing.T) {
	w, _, _ := promptWizard(t, []step{
		conf("use a dataset", true),
		sel("Dataset", 1),
		sel("Version of Refund Eval", 1), // v1
		multi("Records to run", []int{0}),
	})

	ds, _, _, err := w.askDataset(usesInput)
	require.NoError(t, err)
	assert.Equal(t, "V-REFUND-1", ds.DatasetEntityVersion)
	assert.Equal(t, []string{"0"}, ds.Rows)
}

func TestDatasetAtMostFiveRecordsAreTaken(t *testing.T) {
	w, p, out := promptWizard(t, []step{
		conf("use a dataset", true),
		sel("Dataset", 1),
		sel("Version of", 0),
		multi("Records to run", []int{0, 1, 2, 3, 4, 5}), // six: too many
		multi("Records to run", []int{}),                 // none: too few
		multi("Records to run", []int{0, 1, 2, 3, 4}),
	})

	ds, _, _, err := w.askDataset(usesInput)
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Len(t, ds.Rows, 5)
	assert.Equal(t, 2, strings.Count(out.String(), "Choose between 1 and 5 records."))
}

func TestDatasetEdgeCases(t *testing.T) {
	cases := map[string]struct {
		change func(*fakeDatasets)
		want   string
	}{
		"only multi-turn datasets": {func(f *fakeDatasets) { f.datasets = f.datasets[1:2] }, "no datasets a run can use"},
		"no datasets":              {func(f *fakeDatasets) { f.datasets = nil }, "no datasets a run can use"},
		"no versions":              {func(f *fakeDatasets) { delete(f.versions, "D-ALPHA") }, `has no versions`},
		"no records":               {func(f *fakeDatasets) { delete(f.records, "D-ALPHA|V-ALPHA-1") }, "has no records"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			fake := defaultFakeDatasets()
			tc.change(fake)

			w, _, out := promptWizard(t, []step{conf("use a dataset", true), sel("Dataset", 0), sel("Version of", 0)})
			w.datasets = fake

			// the steps after the failing one are never reached, so trim them to what the case needs
			if name == "only multi-turn datasets" || name == "no datasets" {
				w.prompt.(*scriptedPrompter).steps = []step{conf("use a dataset", true)}
			}

			if name == "no versions" {
				w.prompt.(*scriptedPrompter).steps = []step{conf("use a dataset", true), sel("Dataset", 0)}
			}

			ds, _, _, err := w.askDataset(usesInput)
			require.NoError(t, err)
			assert.Nil(t, ds)
			assert.Contains(t, out.String(), tc.want)
		})
	}
}

func TestDatasetReadFailuresAreErrors(t *testing.T) {
	fake := defaultFakeDatasets()
	fake.err = errors.New("503")

	w, _, _ := promptWizard(t, []step{conf("use a dataset", true)})
	w.datasets = fake

	_, _, _, err := w.askDataset(usesInput)
	assert.ErrorContains(t, err, "failed to read the datasets")
	assert.ErrorContains(t, err, "503")
}

func TestDatasetNotAvailableContinuesWithoutOne(t *testing.T) {
	w, _, out := promptWizard(t, []step{conf("use a dataset", true)})
	w.datasets = nil

	ds, _, _, err := w.askDataset(usesInput)
	require.NoError(t, err)
	assert.Nil(t, ds)
	assert.Contains(t, out.String(), "cannot be read here")
}

func TestDatasetRunSkipsTheInputQuestions(t *testing.T) {
	w, p, _ := promptWizard(t, cat(
		firstModel(),
		[]step{sel("Model settings", 1)},
		prompts("", "Answer: {{input}}"),
		[]step{conf("another variant", false), conf("dataset", true), sel("Dataset", 1), sel("Version of", 0), multi("Records to run", []int{0, 1}), conf("evaluators", false)},
	))

	in, err := w.run(context.Background())
	require.NoError(t, err)
	assert.Empty(t, p.steps, "no question for the value of {{input}}: the dataset gives it")
	assert.Equal(t, []string{"0", "1"}, in.Dataset.Rows)
	assert.Empty(t, in.Inputs)
	assert.NoError(t, validatePlaygroundRunInput(normalizePlaygroundRunInput(in)))
}

func TestRecordInputText(t *testing.T) {
	assert.Equal(t, "hello", recordInputText([]interface{}{map[string]interface{}{"input": "hello", "x": "y"}}))
	assert.Equal(t, "a-value", recordInputText([]interface{}{map[string]interface{}{"zeta": "z", "alpha": "a-value"}}), "no input variable: the first by name")
	assert.Equal(t, "plain", recordInputText("plain"))
	assert.Equal(t, "", recordInputText(nil))
	assert.Equal(t, "", recordInputText([]interface{}{}))
	assert.Equal(t, "1", recordInputText(map[string]interface{}{"a": 1}), "a plain object: its first value")
}

// ---------------------------------------------------------------------------
// The rules of a setting
// ---------------------------------------------------------------------------

func TestValidateParamValue(t *testing.T) {
	temp := playgroundModelParameter{Type: "FLOAT", MinValue: f64(0), MaxValue: f64(2)}
	tokens := playgroundModelParameter{Type: "INT", MinValue: f64(1), MaxValue: f64(16384)}
	effort := playgroundModelParameter{Type: "STRING", AllowedValues: []string{"low", "high"}}
	flag := playgroundModelParameter{Type: "BOOLEAN"}
	text := playgroundModelParameter{Type: "STRING"}
	required := playgroundModelParameter{Type: "STRING", Required: true}

	ok := func(p playgroundModelParameter, v string) { assert.NoError(t, validateParamValue(p, v), "%q", v) }
	bad := func(p playgroundModelParameter, v, want string) {
		err := validateParamValue(p, v)
		require.Error(t, err, "%q", v)
		assert.Contains(t, err.Error(), want, "%q", v)
	}

	ok(temp, "0")
	ok(temp, "2")
	ok(temp, "0.75")
	ok(temp, " 1.0 ")
	bad(temp, "2.1", "0 to 2")
	bad(temp, "-0.1", "0 to 2")
	bad(temp, "hot", "must be a number")

	ok(tokens, "16384")
	bad(tokens, "16385", "1 to 16384")
	bad(tokens, "0", "1 to 16384")
	bad(tokens, "10.5", "whole number")

	ok(effort, "low")
	bad(effort, "medium", "one of low, high")

	ok(flag, "true")
	ok(flag, "false")
	bad(flag, "yes", "true or false")

	ok(text, "anything")
	ok(text, "")
	bad(required, "", "required")
}

func TestDescribeParamRange(t *testing.T) {
	assert.Equal(t, "0 to 2", describeParamRange(playgroundModelParameter{Type: "FLOAT", MinValue: f64(0), MaxValue: f64(2)}))
	assert.Equal(t, "0.1 to 0.9", describeParamRange(playgroundModelParameter{Type: "NUMBER", MinValue: f64(0.1), MaxValue: f64(0.9)}))
	assert.Equal(t, "at least 1", describeParamRange(playgroundModelParameter{Type: "INT", MinValue: f64(1)}))
	assert.Equal(t, "at most 8", describeParamRange(playgroundModelParameter{Type: "INT", MaxValue: f64(8)}))
	assert.Equal(t, "a number", describeParamRange(playgroundModelParameter{Type: "DOUBLE"}))
	assert.Equal(t, "one of a, b", describeParamRange(playgroundModelParameter{Type: "STRING", AllowedValues: []string{"a", "b"}}))
	assert.Equal(t, "true or false", describeParamRange(playgroundModelParameter{Type: "BOOLEAN"}))
	assert.Equal(t, "", describeParamRange(playgroundModelParameter{Type: "STRING"}))
}

func TestAnOutOfRangeEditIsRefusedByTheCheck(t *testing.T) {
	// The scripted prompter runs the check on every answer: an out-of-range answer fails the test,
	// so the check is exercised directly here with the same function the prompt uses.
	p := playgroundModelParameter{Key: "temperature", Type: "FLOAT", MinValue: f64(0), MaxValue: f64(2)}
	assert.Error(t, validateParamValue(p, "3"))
	assert.NoError(t, validateParamValue(p, "1.9"))
}

func TestRequiredSettingWithNoDefaultMustBeGiven(t *testing.T) {
	w, p, _ := promptWizard(t, []step{in("Region", "eu")})

	// even with "use all the defaults", a required setting with no default is asked
	got, err := w.askParameter(playgroundModelParameter{Key: "region", Name: "Region", Type: "STRING", Required: true}, true)
	require.NoError(t, err)
	assert.Equal(t, "eu", got)
	assert.Empty(t, p.steps)
}

func TestBooleanSettingIsAChoice(t *testing.T) {
	w, p, _ := promptWizard(t, []step{sel("Prompt cache", 1), sel("Prompt cache", 1)})
	param := playgroundModelParameter{Key: "promptCacheEnabled", Name: "Prompt cache", Type: "BOOLEAN", DefaultValue: "true"}

	got, err := w.askParameter(param, false)
	require.NoError(t, err)
	assert.Equal(t, "false", got, "options are true and false, the second is false")
	assert.Empty(t, p.steps, "keep-or-edit, then the choice")
}

func TestOptionalSettingWithAChoiceCanBeLeftUnset(t *testing.T) {
	w, _, _ := promptWizard(t, []step{sel("Reasoning effort", 1), sel("Reasoning effort", 3)}) // edit, then "Leave it unset"
	param := playgroundModelParameter{Key: "reasoningEffort", Name: "Reasoning effort", Type: "STRING", AllowedValues: []string{"low", "medium", "high"}, DefaultValue: "medium"}

	got, err := w.askParameter(param, false)
	require.NoError(t, err)
	assert.Equal(t, "", got)
}

func TestAskInputsCanAddSeveralInputs(t *testing.T) {
	w, p, _ := promptWizard(t, []step{
		in("{{name}} (input 1)", "Ann"), conf("Add another input", true),
		in("{{name}} (input 2)", "Bob"), conf("Add another input", false),
	})

	rows, err := w.askInputs(promptOf("Hi {{name}}"))
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Equal(t, []playgroundRunInputRow{
		{InputID: "input_1", Values: []playgroundRunVariable{{"name", "Ann"}}},
		{InputID: "input_2", Values: []playgroundRunVariable{{"name", "Bob"}}},
	}, rows)
}

func TestAskInputsStopsAtTheMaximum(t *testing.T) {
	steps := []step{}
	for k := 1; k <= playgroundMaxInputs; k++ {
		steps = append(steps, in(fmt.Sprintf("{{name}} (input %d)", k), "v"))
		if k < playgroundMaxInputs {
			steps = append(steps, conf("Add another input", true))
		}
	}

	w, p, out := promptWizard(t, steps)

	rows, err := w.askInputs(promptOf("Hi {{name}}"))
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Len(t, rows, playgroundMaxInputs)
	assert.Contains(t, out.String(), "That is the most a run can have")
}

func TestDatasetThePromptCanBeEditedToUseAColumn(t *testing.T) {
	w, p, _ := promptWizard(t, append(pickSteps(),
		sel("What should {{me}} be?", 3), // edit the prompt
		sel("User prompt", 1),            // type a new one
		in("User prompt", "Answer {{input}}"),
	))

	ds, inputs, vars, err := w.askDataset(promptOf("Hello {{me}}"))
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	require.NotNil(t, ds, "the dataset is used: the new prompt matches a column")
	assert.Empty(t, inputs)
	assert.Equal(t, "Answer {{input}}", vars[0].Messages[0].Content)
}

func TestDatasetAnotherDatasetCanBeChosenWhenNothingMatches(t *testing.T) {
	w, p, _ := promptWizard(t, append(append(pickSteps(),
		sel("What do you want to do", 1)), // choose another dataset
		append(pickSteps(), sel("What do you want to do", 3))...))

	ds, _, _, err := w.askDataset(promptOf("no placeholder"))
	require.NoError(t, err)
	assert.Empty(t, p.steps, "the dataset is asked for again from the start")
	assert.Nil(t, ds, "and the second one has no match either, so it asks again and the user continues without it")
}

func TestDatasetAnUnmatchedNameCanDropTheDataset(t *testing.T) {
	w, p, out := promptWizard(t, append(pickSteps(), sel("What should {{me}} be?", 5)))

	ds, inputs, _, err := w.askDataset(promptOf("Hello {{me}}"))
	require.NoError(t, err)
	assert.Empty(t, p.steps)
	assert.Nil(t, ds)
	assert.Empty(t, inputs)
	assert.Contains(t, out.String(), "without the dataset")
}
