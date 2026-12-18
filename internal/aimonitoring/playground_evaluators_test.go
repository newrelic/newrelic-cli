//go:build unit

package aimonitoring

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"

	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
)

// evalFake answers the three reads of playgroundEvaluatorAPI, like New Relic does.
type evalFake struct {
	guid   string
	config *aimonitoring.EntityManagementAiEvaluationConfigEntity
	custom []*aimonitoring.EntityManagementCustomEvaluationEntity

	failOn string // "guid", "config" or "custom"

	// what the API key can read about the judge models: nothing, unless a test sets them
	judges   map[string]customEvaluatorJudge
	judgesOK bool
	models   map[string]map[string]bool // provider type -> model ids; a type that is missing cannot be read

	// a failure of those two reads
	judgesErr error
	modelsErr error

	calls       map[string]int
	seenAccount int
	seenGUID    string
}

func (f *evalFake) count(kind string) {
	if f.calls == nil {
		f.calls = map[string]int{}
	}

	f.calls[kind]++
}

func (f *evalFake) ManagedConfigGUID(_ context.Context, accountID int) (string, error) {
	f.count("guid")
	f.seenAccount = accountID

	if f.failOn == "guid" {
		return "", errors.New("guid query failed")
	}

	return f.guid, nil
}

func (f *evalFake) ManagedConfig(_ context.Context, guid string) (*aimonitoring.EntityManagementAiEvaluationConfigEntity, error) {
	f.count("config")
	f.seenGUID = guid

	if f.failOn == "config" {
		return nil, errors.New("config query failed")
	}

	return f.config, nil
}

func (f *evalFake) CustomEvaluators(_ context.Context) ([]*aimonitoring.EntityManagementCustomEvaluationEntity, error) {
	f.count("custom")

	if f.failOn == "custom" {
		return nil, errors.New("custom query failed")
	}

	return f.custom, nil
}

func (f *evalFake) CustomEvaluatorJudges(_ context.Context) (map[string]customEvaluatorJudge, bool, error) {
	f.count("judges")

	if f.judgesErr != nil {
		return nil, false, f.judgesErr
	}

	return f.judges, f.judgesOK, nil
}

func (f *evalFake) ModelIDs(_ context.Context, providerType string) (map[string]bool, error) {
	f.count("models")

	if f.modelsErr != nil {
		return nil, f.modelsErr
	}

	return f.models[providerType], nil
}

func managedConfig(items ...aimonitoring.EntityManagementManagedEvaluationConfig) *aimonitoring.EntityManagementAiEvaluationConfigEntity {
	config := &aimonitoring.EntityManagementAiEvaluationConfigEntity{}
	config.ManagedEvaluationsEntity.Evaluations = items

	return config
}

func managedItem(typ string, enabled bool) aimonitoring.EntityManagementManagedEvaluationConfig {
	return aimonitoring.EntityManagementManagedEvaluationConfig{EvaluationType: aimonitoring.EntityManagementManagedEvaluationType(typ), Enabled: enabled}
}

func customEval(id, name, scopeID string, scopeType aimonitoring.EntityManagementEntityScope) *aimonitoring.EntityManagementCustomEvaluationEntity {
	return &aimonitoring.EntityManagementCustomEvaluationEntity{
		ID:    id,
		Name:  name,
		Scope: aimonitoring.EntityManagementScopedReference{ID: scopeID, Type: scopeType},
	}
}

var (
	scopeAccount      = aimonitoring.EntityManagementEntityScopeTypes.ACCOUNT
	scopeOrganization = aimonitoring.EntityManagementEntityScopeTypes.ORGANIZATION
)

func defaultEvalFake() *evalFake {
	return &evalFake{
		guid: "config-guid",
		config: managedConfig(
			managedItem("TOXICITY", true),
			managedItem("ANSWER_RELEVANCY", true),
			managedItem("TOPIC_CONTROL", false),
			managedItem("PII_LEAKAGE", true),
			managedItem("BIAS", false),
		),
		custom: []*aimonitoring.EntityManagementCustomEvaluationEntity{
			customEval("c2", "zeta judge", "42", scopeAccount),
			customEval("c1", "Alpha judge", "42", scopeAccount),
			customEval("c3", "someone else's", "99", scopeAccount),
			customEval("c4", "org level", "42", scopeOrganization),
		},
	}
}

func TestListPlaygroundEvaluators(t *testing.T) {
	f := defaultEvalFake()

	got, err := listPlaygroundEvaluators(context.Background(), f, 42)
	require.NoError(t, err)

	assert.Equal(t, []playgroundEvaluator{
		{"ANSWER_RELEVANCY", "Answer relevancy", "managed", "available"},
		{"BIAS", "Bias", "managed", "available"},
		{"PII_LEAKAGE", "PII leakage", "managed", "available"},
		{"TOXICITY", "Toxicity", "managed", "available"},
		{"c1", "Alpha judge", "custom", ""},
		{"c2", "zeta judge", "custom", ""},
	}, got, "managed first, then custom, each sorted by name; other accounts' evaluators and the skipped TOPIC_CONTROL are left out")
}

func TestManagedEvaluators(t *testing.T) {
	t.Run("every evaluator of the config is listed, whatever its enabled flag says", func(t *testing.T) {
		f := defaultEvalFake()
		got, err := listManagedPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)

		ids := []string{}
		for _, e := range got {
			ids = append(ids, e.ID)
		}
		// BIAS is switched off in the config, and the playground page lists it anyway; the service runs it when asked.
		assert.ElementsMatch(t, []string{"TOXICITY", "ANSWER_RELEVANCY", "PII_LEAKAGE", "BIAS"}, ids)
		assert.NotContains(t, ids, "TOPIC_CONTROL", "only the types the page hides are left out")
	})

	t.Run("a skipped evaluator is left out even when it is switched on", func(t *testing.T) {
		f := defaultEvalFake()
		f.config = managedConfig(
			managedItem("TOXICITY", true),
			managedItem("TOPIC_CONTROL", true),
			managedItem("topic_control", true),
		)

		got, err := listManagedPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)
		require.Len(t, got, 1, "the service drops TOPIC_CONTROL from a run without a word, and the UI hides it")
		assert.Equal(t, "TOXICITY", got[0].ID)
	})

	t.Run("the same type in two cases is listed once, and a coming-soon type is recognised in any case", func(t *testing.T) {
		f := defaultEvalFake()
		f.config = managedConfig(
			managedItem("TOXICITY", true),
			managedItem("toxicity", true),
			managedItem("Faithfulness", true),
		)

		got, err := listManagedPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)
		require.Len(t, got, 2)

		status := map[string]string{}
		for _, e := range got {
			status[e.ID] = e.Status
		}

		assert.Equal(t, "coming soon", status["Faithfulness"])
		assert.Equal(t, "available", status["TOXICITY"])
	})

	t.Run("looks the config up by account", func(t *testing.T) {
		f := defaultEvalFake()
		_, err := listManagedPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)
		assert.Equal(t, 42, f.seenAccount)
		assert.Equal(t, "config-guid", f.seenGUID)
	})

	t.Run("the config is found with the classic entity search for the account", func(t *testing.T) {
		assert.Equal(t, "domain = 'NGEP' AND type = 'AI_EVALUATION_CONFIG' AND accountId = '42'", playgroundManagedSearchQuery(42))
	})

	t.Run("no config entity: no managed evaluators, and no second read", func(t *testing.T) {
		f := defaultEvalFake()
		f.guid = ""
		got, err := listManagedPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)
		assert.Equal(t, []playgroundEvaluator{}, got)
		assert.Equal(t, 0, f.calls["config"])
	})

	t.Run("repeated and empty types are skipped", func(t *testing.T) {
		f := defaultEvalFake()
		f.config = managedConfig(managedItem("BIAS", true), managedItem("BIAS", true), managedItem("", true), managedItem("  ", true))
		got, err := listManagedPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)
		assert.Equal(t, []playgroundEvaluator{{"BIAS", "Bias", "managed", "available"}}, got)
	})

	t.Run("a config without evaluations", func(t *testing.T) {
		f := defaultEvalFake()
		f.config = managedConfig()
		got, err := listManagedPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)
		assert.Equal(t, []playgroundEvaluator{}, got)
	})

	t.Run("no config at all", func(t *testing.T) {
		f := defaultEvalFake()
		f.config = nil
		got, err := listManagedPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)
		assert.Equal(t, []playgroundEvaluator{}, got)
	})
}

func TestCustomEvaluators(t *testing.T) {
	t.Run("an entity seen twice is listed once", func(t *testing.T) {
		f := &evalFake{custom: []*aimonitoring.EntityManagementCustomEvaluationEntity{
			customEval("a", "A", "42", scopeAccount),
			customEval("a", "A", "42", scopeAccount),
		}}
		got, err := listCustomPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)
		assert.Len(t, got, 1)
	})

	t.Run("only account scoped entities of this account", func(t *testing.T) {
		f := &evalFake{custom: []*aimonitoring.EntityManagementCustomEvaluationEntity{
			customEval("mine", "mine", "42", scopeAccount),
			customEval("other", "other", "420", scopeAccount),
			customEval("org", "org", "42", scopeOrganization),
			customEval("", "no id", "42", scopeAccount),
			nil,
		}}
		got, err := listCustomPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)
		assert.Equal(t, []playgroundEvaluator{{"mine", "mine", "custom", ""}}, got)
	})

	t.Run("no evaluators is an empty list, not null", func(t *testing.T) {
		f := &evalFake{}
		got, err := listCustomPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)
		assert.Equal(t, []playgroundEvaluator{}, got)
	})

	t.Run("names are kept exactly as stored", func(t *testing.T) {
		f := &evalFake{custom: []*aimonitoring.EntityManagementCustomEvaluationEntity{customEval("a", "yossi1 ", "42", scopeAccount)}}
		got, err := listCustomPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)
		assert.Equal(t, "yossi1 ", got[0].Name)
	})
}

func TestEvaluatorsErrors(t *testing.T) {
	for kind, want := range map[string]string{
		"guid":   "failed to look up the managed evaluators config",
		"config": "failed to read the managed evaluators",
		"custom": "failed to read the custom evaluators",
	} {
		f := defaultEvalFake()
		f.failOn = kind
		got, err := listPlaygroundEvaluators(context.Background(), f, 42)
		assert.ErrorContains(t, err, want, kind)
		assert.ErrorContains(t, err, kind+" query failed", kind)
		assert.Nil(t, got, "no partial list is returned")
	}
}

func TestEvaluatorsComingSoon(t *testing.T) {
	f := defaultEvalFake()
	f.config = managedConfig(
		managedItem("TOXICITY", true),
		managedItem("FAITHFULNESS", true),
		managedItem("CONTEXTUAL_RELEVANCY", true),
		managedItem("FAITHFULNESS_COPY", true),
	)

	got, err := listManagedPlaygroundEvaluators(context.Background(), f, 42)
	require.NoError(t, err)

	status := map[string]string{}
	for _, e := range got {
		status[e.ID] = e.Status
	}
	assert.Equal(t, map[string]string{
		"TOXICITY":             "available",
		"FAITHFULNESS":         "coming soon",
		"CONTEXTUAL_RELEVANCY": "coming soon",
		"FAITHFULNESS_COPY":    "available",
	}, status, "only the two evaluators the UI greys out are marked; they are still listed")
}

func TestEvaluatorsOutputKeys(t *testing.T) {
	list := []playgroundEvaluator{
		{"TOXICITY", "Toxicity", "managed", "available"},
		{"FAITHFULNESS", "Faithfulness", "managed", "coming soon"},
		{"c1", "My judge", "custom", ""},
	}

	out, err := json.Marshal(list)
	require.NoError(t, err)
	assert.JSONEq(t, `[
		{"id":"TOXICITY","name":"Toxicity","type":"managed","status":"available"},
		{"id":"FAITHFULNESS","name":"Faithfulness","type":"managed","status":"coming soon"},
		{"id":"c1","name":"My judge","type":"custom"}]`, string(out), "a custom evaluator has no status key")

	y, err := yaml.Marshal(list)
	require.NoError(t, err)
	assert.Contains(t, string(y), "id: TOXICITY")
	assert.Contains(t, string(y), "type: managed")
	assert.Contains(t, string(y), "status: coming soon")
}

func TestAIMonitoringPlaygroundEvaluatorsCommand(t *testing.T) {
	assert.Equal(t, "evaluators", cmdPlaygroundEvaluators.Name())
	assert.Equal(t, cmdPlayground, cmdPlaygroundEvaluators.Parent())
	testcobra.CheckCobraMetadata(t, cmdPlaygroundEvaluators)
	assert.Equal(t, 0, cmdPlaygroundEvaluators.Flags().NFlag())
}

// ---------------------------------------------------------------------------
// The paging of the entity search, which the custom evaluators use through the client
// ---------------------------------------------------------------------------

// searchFake answers the pages of entityManagement.entitySearch.
type searchFake struct {
	pages   []*aimonitoring.EntityManagementEntitySearchResult
	err     error
	cursors []*string
	queries []string
}

func (s *searchFake) search(_ context.Context, cursor *string, query string) (*aimonitoring.EntityManagementEntitySearchResult, error) {
	s.cursors = append(s.cursors, cursor)
	s.queries = append(s.queries, query)

	if s.err != nil {
		return nil, s.err
	}

	i := len(s.cursors) - 1
	if i >= len(s.pages) {
		return &aimonitoring.EntityManagementEntitySearchResult{}, nil
	}

	return s.pages[i], nil
}

func searchPage(next string, entities ...aimonitoring.EntityManagementEntityInterface) *aimonitoring.EntityManagementEntitySearchResult {
	return &aimonitoring.EntityManagementEntitySearchResult{Entities: entities, NextCursor: next}
}

func TestSearchAllEntities(t *testing.T) {
	t.Run("pages are followed with the cursor", func(t *testing.T) {
		s := &searchFake{pages: []*aimonitoring.EntityManagementEntitySearchResult{
			searchPage("cur-2", customEval("a", "A", "42", scopeAccount)),
			searchPage("cur-3", customEval("b", "B", "42", scopeAccount), customEval("c", "C", "42", scopeAccount)),
			searchPage("", customEval("d", "D", "42", scopeAccount)),
		}}

		got, err := searchAllEntities[*aimonitoring.EntityManagementCustomEvaluationEntity](context.Background(), s.search, "type = 'CUSTOM_EVALUATION'")
		require.NoError(t, err)

		ids := []string{}
		for _, e := range got {
			ids = append(ids, e.ID)
		}
		assert.Equal(t, []string{"a", "b", "c", "d"}, ids)

		require.Len(t, s.cursors, 3)
		assert.Nil(t, s.cursors[0], "the first page has no cursor")
		assert.Equal(t, "cur-2", *s.cursors[1])
		assert.Equal(t, "cur-3", *s.cursors[2])
		assert.Equal(t, []string{"type = 'CUSTOM_EVALUATION'", "type = 'CUSTOM_EVALUATION'", "type = 'CUSTOM_EVALUATION'"}, s.queries)
	})

	t.Run("only entities of the asked type are returned", func(t *testing.T) {
		s := &searchFake{pages: []*aimonitoring.EntityManagementEntitySearchResult{
			searchPage("", customEval("a", "A", "42", scopeAccount), &aimonitoring.EntityManagementAiProviderConfigEntity{ID: "p"}),
		}}

		got, err := searchAllEntities[*aimonitoring.EntityManagementCustomEvaluationEntity](context.Background(), s.search, "q")
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, "a", got[0].ID)
	})

	t.Run("an error stops it and no partial list is returned", func(t *testing.T) {
		s := &searchFake{err: errors.New("boom")}

		got, err := searchAllEntities[*aimonitoring.EntityManagementCustomEvaluationEntity](context.Background(), s.search, "q")
		assert.ErrorContains(t, err, "boom")
		assert.Nil(t, got)
	})

	t.Run("a cursor that never ends is cut at the page cap", func(t *testing.T) {
		pages := make([]*aimonitoring.EntityManagementEntitySearchResult, maxEntitySearchPages+5)
		for i := range pages {
			pages[i] = searchPage("more", customEval("e", "x", "42", scopeAccount))
		}
		s := &searchFake{pages: pages}

		got, err := searchAllEntities[*aimonitoring.EntityManagementCustomEvaluationEntity](context.Background(), s.search, "q")
		require.NoError(t, err)
		assert.Len(t, got, maxEntitySearchPages)
		assert.Len(t, s.cursors, maxEntitySearchPages)
	})
}

// ---------------------------------------------------------------------------
// Custom evaluators whose judge model is gone (readable only when the API key can see the model fields)
// ---------------------------------------------------------------------------

// customOnly returns the custom evaluators of a list, whatever number of managed ones come before them.
func customOnly(list []playgroundEvaluator) []playgroundEvaluator {
	out := []playgroundEvaluator{}

	for _, e := range list {
		if e.Type == playgroundEvaluatorCustom {
			out = append(out, e)
		}
	}

	return out
}

func TestCustomEvaluatorsWithAnUnavailableModelAreMarkedDeprecated(t *testing.T) {
	f := defaultEvalFake()
	f.judgesOK = true
	f.judges = map[string]customEvaluatorJudge{
		"c1": {model: "gpt-4o", providerType: "OPENAI"},
		"c2": {model: "gpt-3.5-old", providerType: "OPENAI"},
	}
	f.models = map[string]map[string]bool{"OPENAI": {"gpt-4o": true}}

	got, err := listPlaygroundEvaluators(context.Background(), f, 42)
	require.NoError(t, err)

	assert.Equal(t, []playgroundEvaluator{
		{"c1", "Alpha judge", "custom", ""},
		{"c2", "zeta judge", "custom", "deprecated"},
	}, customOnly(got), "the one whose model is gone says so, the other is untouched")
}

func TestCustomEvaluatorsStillBeingSetUpAreLeftOut(t *testing.T) {
	f := defaultEvalFake()
	f.judgesOK = true
	f.judges = map[string]customEvaluatorJudge{
		"c1": {model: "gpt-4o", providerType: "OPENAI"},
		"c2": {model: "gpt-4o", providerType: "OPENAI", unfinished: true},
	}
	f.models = map[string]map[string]bool{"OPENAI": {"gpt-4o": true}}

	got, err := listPlaygroundEvaluators(context.Background(), f, 42)
	require.NoError(t, err)

	assert.Equal(t, []playgroundEvaluator{{"c1", "Alpha judge", "custom", ""}}, customOnly(got))
}

func TestCustomEvaluatorsAreNotMarkedWhenTheModelsCannotBeRead(t *testing.T) {
	t.Run("the evaluator fields are not readable", func(t *testing.T) {
		f := defaultEvalFake()
		f.models = map[string]map[string]bool{"OPENAI": {"gpt-4o": true}}

		got, err := listPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)

		assert.Equal(t, []playgroundEvaluator{{"c1", "Alpha judge", "custom", ""}, {"c2", "zeta judge", "custom", ""}}, customOnly(got))
		assert.Equal(t, 0, f.calls["models"], "the model list is not even asked for")
	})

	t.Run("the model list is not readable", func(t *testing.T) {
		f := defaultEvalFake()
		f.judgesOK = true
		f.judges = map[string]customEvaluatorJudge{"c1": {model: "gpt-4o", providerType: "OPENAI"}, "c2": {model: "old", providerType: "OPENAI"}}

		got, err := listPlaygroundEvaluators(context.Background(), f, 42)
		require.NoError(t, err)

		assert.Equal(t, []playgroundEvaluator{{"c1", "Alpha judge", "custom", ""}, {"c2", "zeta judge", "custom", ""}}, customOnly(got), "nothing is marked that cannot be known")
	})
}

func TestACustomEvaluatorWithoutAModelIsLeftAlone(t *testing.T) {
	f := defaultEvalFake()
	f.judgesOK = true
	f.judges = map[string]customEvaluatorJudge{"c1": {}}
	f.models = map[string]map[string]bool{"OPENAI": {"gpt-4o": true}}

	got, err := listPlaygroundEvaluators(context.Background(), f, 42)
	require.NoError(t, err)

	assert.Equal(t, "", customOnly(got)[0].Status)
}

func TestModelsAreAskedOncePerProviderType(t *testing.T) {
	f := defaultEvalFake()
	f.judgesOK = true
	f.judges = map[string]customEvaluatorJudge{
		"c1": {model: "gpt-4o", providerType: "OPENAI"},
		"c2": {model: "gpt-4o-mini", providerType: "OPENAI"},
	}
	f.models = map[string]map[string]bool{"OPENAI": {"gpt-4o": true, "gpt-4o-mini": true}}

	_, err := listPlaygroundEvaluators(context.Background(), f, 42)
	require.NoError(t, err)
	assert.Equal(t, 1, f.calls["models"])
}

// ---------------------------------------------------------------------------
// Only "Cannot query field" is skipped; any other failure of those reads is an error
// ---------------------------------------------------------------------------

func TestIsFieldNotReadableError(t *testing.T) {
	assert.True(t, isFieldNotReadableError(errors.New(`Cannot query field "modelConfig" on type "EntityManagementCustomEvaluationEntity".`)))
	assert.True(t, isFieldNotReadableError(fmt.Errorf("failed to read the models: %w", errors.New(`Cannot query field "aiMonitoring" on type "Actor".`))))
	assert.False(t, isFieldNotReadableError(errors.New("401 unauthorized")))
	assert.False(t, isFieldNotReadableError(errors.New("context deadline exceeded")))
	assert.False(t, isFieldNotReadableError(nil))
}

func TestAnotherFailureReadingTheJudgesIsAnError(t *testing.T) {
	f := defaultEvalFake()
	f.judgesErr = errors.New("500 internal server error")

	got, err := listPlaygroundEvaluators(context.Background(), f, 42)
	assert.ErrorContains(t, err, "failed to read the models of the custom evaluators")
	assert.ErrorContains(t, err, "500 internal server error")
	assert.Nil(t, got, "no partial list is returned")
}

func TestAnotherFailureReadingTheModelsIsAnError(t *testing.T) {
	f := defaultEvalFake()
	f.judgesOK = true
	f.judges = map[string]customEvaluatorJudge{"c1": {model: "gpt-4o", providerType: "OPENAI"}}
	f.modelsErr = errors.New("503 service unavailable")

	got, err := listPlaygroundEvaluators(context.Background(), f, 42)
	assert.ErrorContains(t, err, "failed to read the models of provider type OPENAI")
	assert.ErrorContains(t, err, "503 service unavailable")
	assert.Nil(t, got)
}

func TestReadCustomEvaluatorJudges(t *testing.T) {
	notReadable := func(context.Context, string, map[string]interface{}, interface{}) error {
		return errors.New(`Cannot query field "modelConfig" on type "EntityManagementCustomEvaluationEntity".`)
	}
	other := func(context.Context, string, map[string]interface{}, interface{}) error {
		return errors.New("502 bad gateway")
	}

	t.Run("cannot query field: skipped, no error", func(t *testing.T) {
		judges, ok, err := readCustomEvaluatorJudges(context.Background(), notReadable)
		require.NoError(t, err)
		assert.False(t, ok)
		assert.Nil(t, judges)
	})

	t.Run("any other failure is an error", func(t *testing.T) {
		_, ok, err := readCustomEvaluatorJudges(context.Background(), other)
		assert.ErrorContains(t, err, "502 bad gateway")
		assert.False(t, ok)
	})

	t.Run("readable: the judges are returned", func(t *testing.T) {
		readable := func(_ context.Context, _ string, _ map[string]interface{}, resp interface{}) error {
			return json.Unmarshal([]byte(`{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"","entities":[
				{"id":"c1","lastCompletedStep":null,"modelConfig":{"model":"gpt-4o"},"providerConfig":{"providerType":"OPENAI"}},
				{"id":"c2","lastCompletedStep":"MODEL_CONFIG","modelConfig":null,"providerConfig":null}]}}}}`), resp)
		}

		judges, ok, err := readCustomEvaluatorJudges(context.Background(), readable)
		require.NoError(t, err)
		require.True(t, ok)
		assert.Equal(t, customEvaluatorJudge{model: "gpt-4o", providerType: "OPENAI"}, judges["c1"])
		assert.True(t, judges["c2"].unfinished)
	})
}
