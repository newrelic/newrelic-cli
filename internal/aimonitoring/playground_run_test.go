//go:build unit

package aimonitoring

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validRunInput() playgroundRunInput {
	return playgroundRunInput{
		Variations: []playgroundRunVariation{{
			VariationID: "v1", ProviderID: "prov", ModelID: "gpt",
			Messages: []playgroundRunMessage{{Role: "SYSTEM", Content: "be brief"}, {Role: "USER", Content: "hi {{name}}"}},
		}},
		Inputs:     []playgroundRunInputRow{{InputID: "i1", Values: []playgroundRunVariable{{Name: "name", Value: "bob"}}}},
		Evaluators: []string{"TOXICITY"},
	}
}

func TestParsePlaygroundRunFile_JSONAndYAML(t *testing.T) {
	js := `{"variations":[{"variationId":"v1","providerId":"p","modelId":"m","modelParams":[],"messages":[{"role":"USER","content":"x"}]}],"inputs":[],"evaluators":["TOXICITY"]}`
	in, err := parsePlaygroundRunFile([]byte(js))
	require.NoError(t, err)
	assert.Equal(t, "m", in.Variations[0].ModelID)

	y := "variations:\n- variationId: v1\n  providerId: p\n  modelId: m\n  messages:\n  - role: USER\n    content: x\nevaluators:\n- TOXICITY\n"
	in, err = parsePlaygroundRunFile([]byte(y))
	require.NoError(t, err)
	assert.Equal(t, "p", in.Variations[0].ProviderID)
	assert.Equal(t, []string{"TOXICITY"}, in.Evaluators)
}

func TestParsePlaygroundRunFile_Errors(t *testing.T) {
	_, err := parsePlaygroundRunFile([]byte("  \n"))
	assert.ErrorContains(t, err, "empty")

	_, err = parsePlaygroundRunFile([]byte(`{"variatoins":[]}`))
	assert.ErrorContains(t, err, "not valid", "an unknown JSON field is a typo, not to be ignored")

	_, err = parsePlaygroundRunFile([]byte("variatoins: []\n"))
	assert.ErrorContains(t, err, "not valid", "an unknown YAML key is a typo, not to be ignored")
}

func TestNormalizePlaygroundRunInput(t *testing.T) {
	in := playgroundRunInput{
		Variations: []playgroundRunVariation{
			{ProviderID: " p ", ModelID: " m ", Messages: []playgroundRunMessage{{Role: " user ", Content: "a"}}},
			{VariationID: "keep", ProviderID: "p", ModelID: "m"},
		},
		Inputs:     []playgroundRunInputRow{{}},
		Evaluators: []string{" TOXICITY ", "", "TOXICITY", "BIAS"},
	}

	out := normalizePlaygroundRunInput(in)

	assert.Equal(t, "variant_1", out.Variations[0].VariationID)
	assert.Equal(t, "keep", out.Variations[1].VariationID)
	assert.Equal(t, "p", out.Variations[0].ProviderID)
	assert.Equal(t, "m", out.Variations[0].ModelID)
	assert.Equal(t, "USER", out.Variations[0].Messages[0].Role)
	assert.NotNil(t, out.Variations[0].ModelParams)
	assert.Equal(t, "input_1", out.Inputs[0].InputID)
	assert.Equal(t, []string{"TOXICITY", "BIAS"}, out.Evaluators)
	assert.Equal(t, " user ", in.Variations[0].Messages[0].Role, "the input must not be modified")
}

func TestValidatePlaygroundRunInput(t *testing.T) {
	require.NoError(t, validatePlaygroundRunInput(validRunInput()))

	long := strings.Repeat("a", playgroundMaxBlockChars+1)
	many := make([]playgroundRunVariation, playgroundMaxVariants+1)
	for i := range many {
		many[i] = validRunInput().Variations[0]
	}

	cases := map[string]struct {
		change func(*playgroundRunInput)
		want   string
	}{
		"no variations":   {func(in *playgroundRunInput) { in.Variations = nil }, "at least one variation"},
		"too many":        {func(in *playgroundRunInput) { in.Variations = many }, "at most 5 variations"},
		"duplicate id":    {func(in *playgroundRunInput) { in.Variations = append(in.Variations, in.Variations[0]) }, "used twice"},
		"no provider":     {func(in *playgroundRunInput) { in.Variations[0].ProviderID = "" }, "providerId is required"},
		"no model":        {func(in *playgroundRunInput) { in.Variations[0].ModelID = "" }, "modelId is required"},
		"long label":      {func(in *playgroundRunInput) { in.Variations[0].LabelName = strings.Repeat("x", 101) }, "labelName"},
		"no messages":     {func(in *playgroundRunInput) { in.Variations[0].Messages = nil }, "between 1 and 11"},
		"bad role":        {func(in *playgroundRunInput) { in.Variations[0].Messages[0].Role = "BOT" }, "role"},
		"no user message": {func(in *playgroundRunInput) { in.Variations[0].Messages = in.Variations[0].Messages[:1] }, "USER message"},
		"long message":    {func(in *playgroundRunInput) { in.Variations[0].Messages[1].Content = long }, "40000"},
		"empty param key": {func(in *playgroundRunInput) { in.Variations[0].ModelParams = []playgroundRunKV{{Key: " "}} }, "no key"},
		"too many inputs": {func(in *playgroundRunInput) {
			in.Inputs = make([]playgroundRunInputRow, 6)
			for i := range in.Inputs {
				in.Inputs[i].InputID = string(rune('a' + i))
			}
		}, "at most 5 inputs"},
		"duplicate input": {func(in *playgroundRunInput) { in.Inputs = append(in.Inputs, in.Inputs[0]) }, "inputId"},
		"dataset no guid": {func(in *playgroundRunInput) {
			in.Dataset = &playgroundRunDataset{DatasetEntityVersion: "v", Rows: []string{"0"}}
		}, "datasetEntityGuid"},
		"dataset no rows": {func(in *playgroundRunInput) {
			in.Dataset = &playgroundRunDataset{DatasetEntityGuid: "g", DatasetEntityVersion: "v"}
		}, "rows"},
		"dataset no version": {func(in *playgroundRunInput) {
			in.Dataset = &playgroundRunDataset{DatasetEntityGuid: "g", Rows: []string{"0"}}
		}, "datasetEntityVersion is required"},
		"dataset too many rows": {func(in *playgroundRunInput) {
			in.Inputs = nil
			in.Dataset = &playgroundRunDataset{DatasetEntityGuid: "g", DatasetEntityVersion: "v", Rows: []string{"0", "1", "2", "3", "4", "5"}}
		}, "at most 5 rows"},
		"dataset row is an id name": {func(in *playgroundRunInput) {
			in.Inputs = nil
			in.Dataset = &playgroundRunDataset{DatasetEntityGuid: "g", DatasetEntityVersion: "v", Rows: []string{"r1"}}
		}, "is not a row position"},
		"dataset negative row": {func(in *playgroundRunInput) {
			in.Inputs = nil
			in.Dataset = &playgroundRunDataset{DatasetEntityGuid: "g", DatasetEntityVersion: "v", Rows: []string{"-1"}}
		}, "is not a row position"},
		"dataset repeated row": {func(in *playgroundRunInput) {
			in.Inputs = nil
			in.Dataset = &playgroundRunDataset{DatasetEntityGuid: "g", DatasetEntityVersion: "v", Rows: []string{"1", "1"}}
		}, "repeats row 1"},
		"empty message": {func(in *playgroundRunInput) { in.Variations[0].Messages[0].Content = "  " }, "message 1 is empty"},
		"an input row lacks a placeholder's value": {func(in *playgroundRunInput) {
			in.Inputs = []playgroundRunInputRow{{InputID: "i1", Values: []playgroundRunVariable{{Name: "other", Value: "x"}}}}
		}, `a message uses {{name}} but input "i1" has no value for it`},
		"inputs and a dataset together": {func(in *playgroundRunInput) {
			in.Dataset = &playgroundRunDataset{DatasetEntityGuid: "g", DatasetEntityVersion: "v", Rows: []string{"0"}}
		}, "both inputs and a dataset"},
		"placeholders without inputs": {func(in *playgroundRunInput) { in.Inputs = nil }, "placeholders"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			in := validRunInput()
			tc.change(&in)
			assert.ErrorContains(t, validatePlaygroundRunInput(in), tc.want)
		})
	}

	t.Run("a message counts in UTF-16 units, as the service does", func(t *testing.T) {
		in := validRunInput()
		in.Variations[0].Messages[1].Content = strings.Repeat("a", playgroundMaxBlockChars)
		in.Inputs = []playgroundRunInputRow{{InputID: "i1", Values: []playgroundRunVariable{{Name: "name", Value: "x"}}}}
		assert.NoError(t, validatePlaygroundRunInput(in), "exactly 40,000 characters is allowed")

		in.Variations[0].Messages[1].Content = strings.Repeat("😀", playgroundMaxBlockChars/2) // 20,000 emoji = 40,000 units
		assert.NoError(t, validatePlaygroundRunInput(in), "20,000 emoji are exactly 40,000 UTF-16 units")

		in.Variations[0].Messages[1].Content = strings.Repeat("😀", playgroundMaxBlockChars/2+1)
		assert.ErrorContains(t, validatePlaygroundRunInput(in), "40000", "one more emoji is over the service's limit, though it is fewer than 40,000 characters")
	})

	t.Run("placeholders with a dataset are fine", func(t *testing.T) {
		in := validRunInput()
		in.Inputs = nil
		in.Dataset = &playgroundRunDataset{DatasetEntityGuid: "g", DatasetEntityVersion: "v", Rows: []string{"1"}}
		assert.NoError(t, validatePlaygroundRunInput(in))
	})
}

func TestPlaygroundRunVariables(t *testing.T) {
	in := normalizePlaygroundRunInput(validRunInput())
	run, err := playgroundRunVariables(in, "ENTITY")
	require.NoError(t, err)

	assert.Equal(t, "ENTITY", run["playgroundEntityGuid"])
	assert.Contains(t, run, "variations")
	assert.Contains(t, run, "inputs")
	assert.Equal(t, []interface{}{"TOXICITY"}, run["evaluators"])
	assert.NotContains(t, run, "dataset")

	v := run["variations"].([]interface{})[0].(map[string]interface{})
	assert.Equal(t, "gpt", v["modelId"])
	assert.Equal(t, "prov", v["providerId"])

	in.Evaluators, in.Inputs = nil, nil
	run, err = playgroundRunVariables(in, "E")
	require.NoError(t, err)
	assert.NotContains(t, run, "evaluators")
	assert.NotContains(t, run, "inputs")
}

// fakeGraph answers each query by its text and records the calls.
type fakeGraph struct {
	pages   []string // entity search responses, one per page
	created string
	runID   string
	errOn   string
	calls   []string
	vars    map[string]map[string]interface{}
}

func (f *fakeGraph) fn() playgroundGraphFunc {
	return func(_ context.Context, query string, variables map[string]interface{}, resp interface{}) error {
		key := ""

		switch {
		case strings.Contains(query, "aiPlaygroundRunPlayground"):
			key = "run"
		case strings.Contains(query, "entityManagementCreateAiPlayground"):
			key = "create"
		case strings.Contains(query, "AI_PLAYGROUND"):
			key = "search"
		}

		f.calls = append(f.calls, key)
		if f.vars == nil {
			f.vars = map[string]map[string]interface{}{}
		}
		f.vars[key] = variables

		if f.errOn == key {
			return errors.New("Cannot query field \"" + key + "\"")
		}

		switch key {
		case "search":
			idx := 0
			for _, c := range f.calls {
				if c == "search" {
					idx++
				}
			}
			return json.Unmarshal([]byte(f.pages[idx-1]), resp)
		case "create":
			return json.Unmarshal([]byte(`{"entityManagementCreateAiPlayground":{"entity":{"id":"`+f.created+`"}}}`), resp)
		case "run":
			return json.Unmarshal([]byte(`{"aiPlaygroundRunPlayground":{"runId":"`+f.runID+`"}}`), resp)
		}

		return errors.New("unexpected query")
	}
}

const searchPageMatch = `{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"","entities":[
 {"id":"OTHER","name":"7:1:defaultconfig","scope":{"id":"1","type":"ACCOUNT"}},
 {"id":"WRONGACCT","name":"7:1:defaultconfig","scope":{"id":"2","type":"ACCOUNT"}},
 {"id":"MINE","name":"7:1:defaultconfig","scope":{"id":"1","type":"ACCOUNT"}}]}}}}`

func TestFindPlaygroundEntity(t *testing.T) {
	f := &fakeGraph{pages: []string{
		`{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"c2","entities":[{"id":"X","name":"8:1:defaultconfig","scope":{"id":"1","type":"ACCOUNT"}}]}}}}`,
		`{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"","entities":[{"id":"WRONGACCT","name":"7:1:defaultconfig","scope":{"id":"2","type":"ACCOUNT"}},{"id":"MINE","name":"7:1:defaultconfig","scope":{"id":"1","type":"ACCOUNT"}}]}}}}`,
	}}

	id, err := findPlaygroundEntity(context.Background(), f.fn(), 1, 7)
	require.NoError(t, err)
	assert.Equal(t, "MINE", id, "matches name, account and follows the cursor")
	assert.Equal(t, "c2", f.vars["search"]["cursor"])
}

func TestFindPlaygroundEntity_None(t *testing.T) {
	f := &fakeGraph{pages: []string{`{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"","entities":[]}}}}`}}
	id, err := findPlaygroundEntity(context.Background(), f.fn(), 1, 7)
	require.NoError(t, err)
	assert.Empty(t, id)
}

func TestGetOrCreatePlaygroundEntity(t *testing.T) {
	t.Run("reuses the existing entity", func(t *testing.T) {
		f := &fakeGraph{pages: []string{searchPageMatch}, created: "NEW"}
		id, err := getOrCreatePlaygroundEntity(context.Background(), f.fn(), 1, 7)
		require.NoError(t, err)
		assert.Equal(t, "OTHER", id)
		assert.NotContains(t, f.calls, "create")
	})

	t.Run("creates when missing", func(t *testing.T) {
		f := &fakeGraph{pages: []string{`{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"","entities":[]}}}}`}, created: "NEW"}
		id, err := getOrCreatePlaygroundEntity(context.Background(), f.fn(), 1, 7)
		require.NoError(t, err)
		assert.Equal(t, "NEW", id)

		entity := f.vars["create"]["entity"].(map[string]interface{})
		assert.Equal(t, "7:1:defaultconfig", entity["name"])
		assert.Equal(t, map[string]interface{}{"id": "1", "type": "ACCOUNT"}, entity["scope"])
		assert.Equal(t, 0, entity["versionCount"])
	})

	t.Run("create returning no id is an error", func(t *testing.T) {
		f := &fakeGraph{pages: []string{`{"actor":{"entityManagement":{"entitySearch":{"entities":[]}}}}`}}
		_, err := getOrCreatePlaygroundEntity(context.Background(), f.fn(), 1, 7)
		assert.ErrorContains(t, err, "no id")
	})

	t.Run("lookup error stops before creating", func(t *testing.T) {
		f := &fakeGraph{errOn: "search"}
		_, err := getOrCreatePlaygroundEntity(context.Background(), f.fn(), 1, 7)
		assert.ErrorContains(t, err, "look up")
		assert.NotContains(t, f.calls, "create")
	})

	t.Run("create error is wrapped", func(t *testing.T) {
		f := &fakeGraph{pages: []string{`{"actor":{"entityManagement":{"entitySearch":{"entities":[]}}}}`}, errOn: "create"}
		_, err := getOrCreatePlaygroundEntity(context.Background(), f.fn(), 1, 7)
		assert.ErrorContains(t, err, "create the playground entity")
	})
}

func TestStartPlaygroundRun(t *testing.T) {
	f := &fakeGraph{runID: "run-123"}
	in := normalizePlaygroundRunInput(validRunInput())

	id, err := startPlaygroundRun(context.Background(), f.fn(), in, "ENTITY")
	require.NoError(t, err)
	assert.Equal(t, "run-123", id)

	run := f.vars["run"]["run"].(map[string]interface{})
	assert.Equal(t, "ENTITY", run["playgroundEntityGuid"])

	f = &fakeGraph{runID: ""}
	_, err = startPlaygroundRun(context.Background(), f.fn(), in, "E")
	assert.ErrorContains(t, err, "no run id")

	f = &fakeGraph{errOn: "run"}
	_, err = startPlaygroundRun(context.Background(), f.fn(), in, "E")
	assert.ErrorContains(t, err, "start the run")
}

func TestLoadStartedRunMeta_RetriesUntilFound(t *testing.T) {
	attempts := 0
	slept := 0
	nrql := func(ctx context.Context, q string) ([]nrdb.NRDBResult, error) {
		attempts++
		return nil, nil // no blob row: not found yet
	}

	now := time.Unix(0, 0)
	opts := playgroundPollOptions{
		now:   func() time.Time { return now },
		sleep: func(ctx context.Context, d time.Duration) error { slept++; now = now.Add(d); return nil },
	}

	_, err := loadStartedRunMeta(context.Background(), nrql, "run", 7*time.Second, opts)
	assert.ErrorIs(t, err, errPlaygroundRunNotFound)
	assert.Equal(t, 4, attempts, "tries at 0s, 2s, 4s, 6s; a sleep to 8s would pass the 7s deadline")
	assert.Equal(t, 3, slept)
}

func TestLoadStartedRunMeta_OtherErrorsAreNotRetried(t *testing.T) {
	attempts := 0
	nrql := func(ctx context.Context, q string) ([]nrdb.NRDBResult, error) {
		attempts++
		return nil, errors.New("boom")
	}

	_, err := loadStartedRunMeta(context.Background(), nrql, "run", time.Minute, playgroundPollOptions{
		sleep: func(ctx context.Context, d time.Duration) error { t.Fatal("must not sleep"); return nil },
	})
	assert.ErrorContains(t, err, "boom")
	assert.Equal(t, 1, attempts)
}

func TestFindPlaygroundEntityNeverReportsNotFoundWhenTheSearchRanOutOfPages(t *testing.T) {
	endless := func(_ context.Context, _ string, _ map[string]interface{}, resp interface{}) error {
		return json.Unmarshal([]byte(`{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"more","entities":[]}}}}`), resp)
	}

	id, err := getOrCreatePlaygroundEntity(context.Background(), endless, 1, 7)
	require.Error(t, err, "not found is not certain, so a second entity must not be created")
	assert.Empty(t, id)
	assert.Contains(t, err.Error(), "not creating another one")
}
