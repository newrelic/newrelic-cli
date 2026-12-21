//go:build unit

package aimonitoring

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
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

func TestToClientRunInput(t *testing.T) {
	in := normalizePlaygroundRunInput(validRunInput())
	run := toClientRunInput(in, "ENTITY")

	assert.Equal(t, "ENTITY", run.PlaygroundEntityGUID)
	assert.Equal(t, []string{"TOXICITY"}, run.Evaluators)
	assert.Nil(t, run.Dataset, "a run without a dataset leaves the field out")
	require.Len(t, run.Variations, len(in.Variations))
	assert.Equal(t, "gpt", run.Variations[0].ModelId)
	assert.Equal(t, "prov", run.Variations[0].ProviderId)
	assert.Equal(t, in.Variations[0].VariationID, run.Variations[0].VariationId)
	require.Len(t, run.Inputs, len(in.Inputs))

	t.Run("messages, params and input values are carried over", func(t *testing.T) {
		in := playgroundRunInput{
			Variations: []playgroundRunVariation{{
				VariationID: "v1", LabelName: "A", ProviderID: "p", ModelID: "m",
				ModelParams: []playgroundRunKV{{Key: "temperature", Value: "0.2"}},
				Messages:    []playgroundRunMessage{{Role: "SYSTEM", Content: "be brief"}, {Role: "USER", Content: "say {{w}}"}},
			}},
			Inputs: []playgroundRunInputRow{{InputID: "i1", ExpectedOutput: "hi", Context: "ctx", Values: []playgroundRunVariable{{Name: "w", Value: "hi"}}}},
		}

		run := toClientRunInput(in, "E")
		assert.Equal(t, []aimonitoring.AiPlaygroundPlaygroundModelParam{{Key: "temperature", Value: "0.2"}}, run.Variations[0].ModelParams)
		assert.Equal(t, []aimonitoring.AiPlaygroundPlaygroundMessageInput{{Role: "SYSTEM", Content: "be brief"}, {Role: "USER", Content: "say {{w}}"}}, run.Variations[0].Messages)
		assert.Equal(t, []aimonitoring.AiPlaygroundPlaygroundInputRow{{
			InputId: "i1", ExpectedOutput: "hi", Context: "ctx",
			Values: []aimonitoring.AiPlaygroundPlaygroundVariableValue{{Name: "w", Value: "hi"}},
		}}, run.Inputs)
	})

	t.Run("no evaluators is an empty list, not null; no inputs are left out", func(t *testing.T) {
		in.Evaluators, in.Inputs = nil, nil
		run := toClientRunInput(in, "E")
		assert.NotNil(t, run.Evaluators)
		assert.Empty(t, run.Evaluators)

		raw, err := json.Marshal(run)
		require.NoError(t, err)
		assert.Contains(t, string(raw), `"evaluators":[]`)
		assert.NotContains(t, string(raw), `"inputs"`)
		assert.NotContains(t, string(raw), `"dataset"`, "the playground service must not get an empty dataset object")
	})

	t.Run("a dataset is sent as one, with its rows", func(t *testing.T) {
		in.Inputs = nil
		in.Dataset = &playgroundRunDataset{DatasetEntityGuid: "g", DatasetEntityVersion: "v", Rows: []string{"0", "2"}}

		run := toClientRunInput(in, "E")
		require.NotNil(t, run.Dataset)
		assert.Equal(t, aimonitoring.AiPlaygroundPlaygroundDatasetInput{DatasetEntityGUID: "g", DatasetEntityVersion: "v", Rows: []string{"0", "2"}}, *run.Dataset)
	})
}

// fakeRunAPI answers the three calls of starting a run and records them.
type fakeRunAPI struct {
	pages   []*aimonitoring.AiPlaygroundEntitySearchResult // one per search call
	created string
	runID   string
	errOn   string // "search", "create" or "run"

	calls   []string
	cursors []*string
	started aimonitoring.AiPlaygroundRunPlaygroundInput
}

func (f *fakeRunAPI) SearchPlaygrounds(_ context.Context, cursor *string) (*aimonitoring.AiPlaygroundEntitySearchResult, error) {
	f.calls = append(f.calls, "search")
	f.cursors = append(f.cursors, cursor)

	if f.errOn == "search" {
		return nil, errors.New("search failed")
	}

	n := len(f.cursors)
	if n > len(f.pages) {
		return &aimonitoring.AiPlaygroundEntitySearchResult{}, nil
	}

	return f.pages[n-1], nil
}

func (f *fakeRunAPI) CreatePlayground(_ context.Context, _ int, _ int64) (string, error) {
	f.calls = append(f.calls, "create")

	if f.errOn == "create" {
		return "", errors.New("create failed")
	}

	return f.created, nil
}

func (f *fakeRunAPI) StartRun(_ context.Context, run aimonitoring.AiPlaygroundRunPlaygroundInput) (string, error) {
	f.calls = append(f.calls, "run")
	f.started = run

	if f.errOn == "run" {
		return "", errors.New("run failed")
	}

	return f.runID, nil
}

func playgroundPage(next string, entities ...aimonitoring.AiPlaygroundEntity) *aimonitoring.AiPlaygroundEntitySearchResult {
	return &aimonitoring.AiPlaygroundEntitySearchResult{Entities: entities, NextCursor: next}
}

func playgroundOf(id, name, scopeID string) aimonitoring.AiPlaygroundEntity {
	return aimonitoring.AiPlaygroundEntity{
		ID: id, Name: name,
		Scope: aimonitoring.EntityManagementScopedReference{ID: scopeID, Type: aimonitoring.EntityManagementEntityScopeTypes.ACCOUNT},
	}
}

func TestFindPlaygroundEntity(t *testing.T) {
	f := &fakeRunAPI{pages: []*aimonitoring.AiPlaygroundEntitySearchResult{
		playgroundPage("c2", playgroundOf("X", "8:1:defaultconfig", "1")),
		playgroundPage("", playgroundOf("WRONGACCT", "7:1:defaultconfig", "2"), playgroundOf("MINE", "7:1:defaultconfig", "1")),
	}}

	id, err := findPlaygroundEntity(context.Background(), f, 1, 7)
	require.NoError(t, err)
	assert.Equal(t, "MINE", id, "matches name, account and follows the cursor")
	require.Len(t, f.cursors, 2)
	assert.Nil(t, f.cursors[0], "the first page has no cursor")
	assert.Equal(t, "c2", *f.cursors[1])
}

func TestFindPlaygroundEntity_None(t *testing.T) {
	f := &fakeRunAPI{pages: []*aimonitoring.AiPlaygroundEntitySearchResult{playgroundPage("")}}
	id, err := findPlaygroundEntity(context.Background(), f, 1, 7)
	require.NoError(t, err)
	assert.Empty(t, id)
}

func TestGetOrCreatePlaygroundEntity(t *testing.T) {
	t.Run("reuses the existing entity", func(t *testing.T) {
		f := &fakeRunAPI{pages: []*aimonitoring.AiPlaygroundEntitySearchResult{
			playgroundPage("", playgroundOf("OTHER", "7:1:defaultconfig", "1"), playgroundOf("WRONGACCT", "7:1:defaultconfig", "2")),
		}, created: "NEW"}
		id, err := getOrCreatePlaygroundEntity(context.Background(), f, 1, 7)
		require.NoError(t, err)
		assert.Equal(t, "OTHER", id)
		assert.NotContains(t, f.calls, "create")
	})

	t.Run("creates when missing", func(t *testing.T) {
		f := &fakeRunAPI{pages: []*aimonitoring.AiPlaygroundEntitySearchResult{playgroundPage("")}, created: "NEW"}
		id, err := getOrCreatePlaygroundEntity(context.Background(), f, 1, 7)
		require.NoError(t, err)
		assert.Equal(t, "NEW", id)
		assert.Equal(t, []string{"search", "create"}, f.calls)
	})

	t.Run("lookup error stops before creating", func(t *testing.T) {
		f := &fakeRunAPI{errOn: "search"}
		_, err := getOrCreatePlaygroundEntity(context.Background(), f, 1, 7)
		assert.ErrorContains(t, err, "look up")
		assert.NotContains(t, f.calls, "create")
	})

	t.Run("a create error is returned", func(t *testing.T) {
		f := &fakeRunAPI{pages: []*aimonitoring.AiPlaygroundEntitySearchResult{playgroundPage("")}, errOn: "create"}
		_, err := getOrCreatePlaygroundEntity(context.Background(), f, 1, 7)
		assert.ErrorContains(t, err, "create failed")
	})
}

// fakeCreateGraph answers the one hand-written call, the creation of the playground entity.
type fakeCreateGraph struct {
	id   string
	err  error
	vars map[string]interface{}
}

func (f *fakeCreateGraph) fn() playgroundGraphFunc {
	return func(_ context.Context, _ string, variables map[string]interface{}, resp interface{}) error {
		f.vars = variables

		if f.err != nil {
			return f.err
		}

		return json.Unmarshal([]byte(`{"entityManagementCreateAiPlayground":{"entity":{"id":"`+f.id+`"}}}`), resp)
	}
}

func TestCreatePlaygroundEntity(t *testing.T) {
	t.Run("sends the entity and returns its id", func(t *testing.T) {
		f := &fakeCreateGraph{id: "NEW"}
		id, err := createPlaygroundEntity(context.Background(), f.fn(), 1, 7)
		require.NoError(t, err)
		assert.Equal(t, "NEW", id)

		entity := f.vars["entity"].(map[string]interface{})
		assert.Equal(t, "7:1:defaultconfig", entity["name"])
		assert.Equal(t, map[string]interface{}{"id": "1", "type": "ACCOUNT"}, entity["scope"])
		assert.Equal(t, 0, entity["versionCount"])
	})

	t.Run("no id is an error", func(t *testing.T) {
		f := &fakeCreateGraph{}
		_, err := createPlaygroundEntity(context.Background(), f.fn(), 1, 7)
		assert.ErrorContains(t, err, "no id")
	})

	t.Run("an API key that cannot see the call is pointed to the playground page", func(t *testing.T) {
		for _, raw := range []string{
			`Cannot query field "entityManagementCreateAiPlayground" on type "RootMutationType".`,
			`Unknown type "EntityManagementAiPlaygroundEntityCreateInput".`,
		} {
			f := &fakeCreateGraph{err: errors.New(raw)}
			_, err := createPlaygroundEntity(context.Background(), f.fn(), 1, 7)
			require.ErrorIs(t, err, errPlaygroundCannotCreate)
			assert.Contains(t, err.Error(), "Open the AI Monitoring playground in the New Relic UI")
			assert.NotContains(t, err.Error(), "Cannot query field", "the raw GraphQL error is not shown")
			assert.NotContains(t, err.Error(), "Unknown type")
		}
	})

	t.Run("any other failure is wrapped, not hidden", func(t *testing.T) {
		f := &fakeCreateGraph{err: errors.New("503 service unavailable")}
		_, err := createPlaygroundEntity(context.Background(), f.fn(), 1, 7)
		assert.ErrorContains(t, err, "failed to create the playground entity")
		assert.ErrorContains(t, err, "503 service unavailable")
		assert.NotErrorIs(t, err, errPlaygroundCannotCreate)
	})
}

func TestStartPlaygroundRun(t *testing.T) {
	f := &fakeRunAPI{runID: "run-123"}
	in := normalizePlaygroundRunInput(validRunInput())

	id, err := startPlaygroundRun(context.Background(), f, in, "ENTITY")
	require.NoError(t, err)
	assert.Equal(t, "run-123", id)
	assert.Equal(t, "ENTITY", f.started.PlaygroundEntityGUID)
	assert.Equal(t, "gpt", f.started.Variations[0].ModelId)

	f = &fakeRunAPI{runID: ""}
	_, err = startPlaygroundRun(context.Background(), f, in, "E")
	assert.ErrorContains(t, err, "no run id")

	f = &fakeRunAPI{errOn: "run"}
	_, err = startPlaygroundRun(context.Background(), f, in, "E")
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

type endlessSearch struct{}

func (endlessSearch) SearchPlaygrounds(context.Context, *string) (*aimonitoring.AiPlaygroundEntitySearchResult, error) {
	return playgroundPage("more"), nil
}

func (endlessSearch) CreatePlayground(context.Context, int, int64) (string, error) {
	return "SHOULD-NOT-BE-CREATED", nil
}

func (endlessSearch) StartRun(context.Context, aimonitoring.AiPlaygroundRunPlaygroundInput) (string, error) {
	return "", nil
}

func TestFindPlaygroundEntityNeverReportsNotFoundWhenTheSearchRanOutOfPages(t *testing.T) {
	id, err := getOrCreatePlaygroundEntity(context.Background(), endlessSearch{}, 1, 7)
	require.Error(t, err, "not found is not certain, so a second entity must not be created")
	assert.Empty(t, id)
	assert.Contains(t, err.Error(), "not creating another one")
}

func TestRunPlaygroundVariablesKeepsRequiredLists(t *testing.T) {
	// A variant with no parameters (the default settings), no inputs and no evaluators.
	in := playgroundRunInput{Variations: []playgroundRunVariation{{
		VariationID: "variant_1", LabelName: "A", ProviderID: "p", ModelID: "gpt-4o",
		Messages: []playgroundRunMessage{{Role: "USER", Content: "hi"}},
	}}}

	vars, err := runPlaygroundVariables(toClientRunInput(in, "GUID"))
	require.NoError(t, err)

	raw, err := json.Marshal(vars)
	require.NoError(t, err)

	var got struct {
		Run struct {
			Variations []map[string]interface{} `json:"variations"`
			Evaluators []interface{}            `json:"evaluators"`
		} `json:"run"`
	}

	require.NoError(t, json.Unmarshal(raw, &got))
	require.Len(t, got.Run.Variations, 1)
	require.Contains(t, string(raw), `"modelParams":[]`)
	require.NotNil(t, got.Run.Evaluators)
	require.Equal(t, []interface{}{}, got.Run.Variations[0]["modelParams"])
}

func TestRunPlaygroundVariablesKeepsInputValuesAndDatasetRows(t *testing.T) {
	in := playgroundRunInput{
		Variations: []playgroundRunVariation{{VariationID: "v", ProviderID: "p", ModelID: "m", Messages: []playgroundRunMessage{{Role: "USER", Content: "x"}}}},
		Inputs:     []playgroundRunInputRow{{InputID: "input_1"}},
	}

	vars, err := runPlaygroundVariables(toClientRunInput(in, "GUID"))
	require.NoError(t, err)

	raw, _ := json.Marshal(vars)
	require.Contains(t, string(raw), `"values":[]`)

	in.Inputs = nil
	in.Dataset = &playgroundRunDataset{DatasetEntityGuid: "D"}

	vars, err = runPlaygroundVariables(toClientRunInput(in, "GUID"))
	require.NoError(t, err)

	raw, _ = json.Marshal(vars)
	require.Contains(t, string(raw), `"rows":[]`)
}
