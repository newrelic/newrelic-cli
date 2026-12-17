//go:build unit

package aimonitoring

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
)

// evalFake answers the three queries with canned JSON, like NerdGraph does.
type evalFake struct {
	t *testing.T

	guidJSON    string
	entityJSON  string
	customPages []string // one JSON document per page

	detailPages []string          // pages of the evaluators' model fields; none means the API key cannot read them
	models      map[string]string // provider type -> JSON of its models; none means the model list cannot be read

	failOn string // "guid", "entity" or "custom"
	calls  map[string]int
	vars   []map[string]interface{}
}

func (f *evalFake) run(_ context.Context, query string, variables map[string]interface{}, resp interface{}) error {
	if f.calls == nil {
		f.calls = map[string]int{}
	}

	var kind, body string

	switch query {
	case playgroundManagedGuidQuery:
		kind, body = "guid", f.guidJSON
	case playgroundManagedEntityQuery:
		kind, body = "entity", f.entityJSON
	case playgroundCustomEvaluatorsQuery:
		kind = "custom"
		page := f.calls["custom"]
		if page < len(f.customPages) {
			body = f.customPages[page]
		} else {
			body = `{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"","entities":[]}}}}`
		}
	case playgroundCustomEvaluatorDetailsQuery:
		kind = "details"
		page := f.calls["details"]
		if page >= len(f.detailPages) {
			f.calls[kind]++

			return errors.New(`Cannot query field "modelConfig"`)
		}

		body = f.detailPages[page]
	case playgroundModelsQuery:
		kind = "models"
		pt, _ := variables["providerType"].(string)

		var ok bool
		if body, ok = f.models[pt]; !ok {
			f.calls[kind]++

			return errors.New(`Cannot query field "modelsForProvider"`)
		}
	default:
		f.t.Fatalf("unexpected query: %s", query)
	}

	f.calls[kind]++
	f.vars = append(f.vars, variables)

	if f.failOn == kind {
		return errors.New(kind + " query failed")
	}

	return json.Unmarshal([]byte(body), resp)
}

func guidJSON(guid string) string {
	if guid == "" {
		return `{"actor":{"entitySearch":{"results":{"entities":[]}}}}`
	}

	return fmt.Sprintf(`{"actor":{"entitySearch":{"results":{"entities":[{"guid":%q}]}}}}`, guid)
}

func managedJSON(items ...string) string {
	return `{"actor":{"entityManagement":{"entity":{"managedEvaluationsEntity":{"evaluations":[` + strings.Join(items, ",") + `]}}}}}`
}

func managedItem(typ string, enabled interface{}) string {
	if enabled == nil {
		return fmt.Sprintf(`{"evaluationType":%q}`, typ)
	}

	return fmt.Sprintf(`{"evaluationType":%q,"enabled":%v}`, typ, enabled)
}

func customItem(id, name, scopeID, scopeType string) string {
	return fmt.Sprintf(`{"id":%q,"name":%q,"scope":{"id":%q,"type":%q}}`, id, name, scopeID, scopeType)
}

func customPage(next string, items ...string) string {
	return fmt.Sprintf(`{"actor":{"entityManagement":{"entitySearch":{"nextCursor":%q,"entities":[%s]}}}}`, next, strings.Join(items, ","))
}

func defaultEvalFake(t *testing.T) *evalFake {
	return &evalFake{
		t:        t,
		guidJSON: guidJSON("config-guid"),
		entityJSON: managedJSON(
			managedItem("TOXICITY", true),
			managedItem("ANSWER_RELEVANCY", true),
			managedItem("TOPIC_CONTROL", false),
			managedItem("PII_LEAKAGE", nil),
		),
		customPages: []string{customPage("",
			customItem("c2", "zeta judge", "42", "ACCOUNT"),
			customItem("c1", "Alpha judge", "42", "ACCOUNT"),
			customItem("c3", "someone else's", "99", "ACCOUNT"),
			customItem("c4", "org level", "42", "ORGANIZATION"),
		)},
	}
}

func TestListPlaygroundEvaluators(t *testing.T) {
	f := defaultEvalFake(t)

	got, err := listPlaygroundEvaluators(context.Background(), f.run, 42)
	require.NoError(t, err)

	assert.Equal(t, []playgroundEvaluator{
		{"ANSWER_RELEVANCY", "Answer relevancy", "managed", "available"},
		{"PII_LEAKAGE", "PII leakage", "managed", "available"},
		{"TOXICITY", "Toxicity", "managed", "available"},
		{"c1", "Alpha judge", "custom", ""},
		{"c2", "zeta judge", "custom", ""},
	}, got, "managed first, then custom, each sorted by name; other accounts' evaluators and switched-off ones are left out")
}

func TestManagedEvaluators(t *testing.T) {
	t.Run("a switched off evaluator is left out, an unset flag counts as on", func(t *testing.T) {
		f := defaultEvalFake(t)
		got, err := listManagedPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)

		ids := []string{}
		for _, e := range got {
			ids = append(ids, e.ID)
		}
		assert.ElementsMatch(t, []string{"TOXICITY", "ANSWER_RELEVANCY", "PII_LEAKAGE"}, ids)
		assert.NotContains(t, ids, "TOPIC_CONTROL")
	})

	t.Run("a skipped evaluator is left out even when it is switched on", func(t *testing.T) {
		f := defaultEvalFake(t)
		f.entityJSON = managedJSON(
			managedItem("TOXICITY", true),
			managedItem("TOPIC_CONTROL", true),
			managedItem("topic_control", nil),
		)

		got, err := listManagedPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)
		require.Len(t, got, 1, "the service drops TOPIC_CONTROL from a run without a word, and the UI hides it")
		assert.Equal(t, "TOXICITY", got[0].ID)
	})

	t.Run("the same type in two cases is listed once, and a coming-soon type is recognised in any case", func(t *testing.T) {
		f := defaultEvalFake(t)
		f.entityJSON = managedJSON(
			managedItem("TOXICITY", true),
			managedItem("toxicity", true),
			managedItem("Faithfulness", true),
		)

		got, err := listManagedPlaygroundEvaluators(context.Background(), f.run, 42)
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
		f := defaultEvalFake(t)
		_, err := listManagedPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)
		assert.Equal(t, "domain = 'NGEP' AND type = 'AI_EVALUATION_CONFIG' AND accountId = '42'", f.vars[0]["query"])
		assert.Equal(t, "config-guid", f.vars[1]["id"])
	})

	t.Run("no config entity: no managed evaluators, and no second query", func(t *testing.T) {
		f := defaultEvalFake(t)
		f.guidJSON = guidJSON("")
		got, err := listManagedPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)
		assert.Equal(t, []playgroundEvaluator{}, got)
		assert.Equal(t, 0, f.calls["entity"])
	})

	t.Run("repeated and empty types are skipped", func(t *testing.T) {
		f := defaultEvalFake(t)
		f.entityJSON = managedJSON(managedItem("BIAS", true), managedItem("BIAS", true), managedItem("", true), managedItem("  ", true))
		got, err := listManagedPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)
		assert.Equal(t, []playgroundEvaluator{{"BIAS", "Bias", "managed", "available"}}, got)
	})

	t.Run("an entity without evaluations", func(t *testing.T) {
		f := defaultEvalFake(t)
		f.entityJSON = `{"actor":{"entityManagement":{"entity":{}}}}`
		got, err := listManagedPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)
		assert.Equal(t, []playgroundEvaluator{}, got)
	})
}

func TestCustomEvaluators(t *testing.T) {
	t.Run("pages are followed with the cursor", func(t *testing.T) {
		f := &evalFake{t: t, customPages: []string{
			customPage("cur-2", customItem("a", "A", "42", "ACCOUNT")),
			customPage("cur-3", customItem("b", "B", "99", "ACCOUNT"), customItem("c", "C", "42", "ACCOUNT")),
			customPage("", customItem("d", "D", "42", "ACCOUNT")),
		}}
		got, err := listCustomPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)

		ids := []string{}
		for _, e := range got {
			ids = append(ids, e.ID)
		}
		assert.Equal(t, []string{"a", "c", "d"}, ids)
		assert.Equal(t, 3, f.calls["custom"])
		assert.Nil(t, f.vars[0]["cursor"], "the first page has no cursor")
		assert.Equal(t, "cur-2", f.vars[1]["cursor"])
		assert.Equal(t, "cur-3", f.vars[2]["cursor"])
	})

	t.Run("an entity seen on two pages is listed once", func(t *testing.T) {
		f := &evalFake{t: t, customPages: []string{
			customPage("next", customItem("a", "A", "42", "ACCOUNT")),
			customPage("", customItem("a", "A", "42", "ACCOUNT")),
		}}
		got, err := listCustomPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)
		assert.Len(t, got, 1)
	})

	t.Run("only account scoped entities of this account", func(t *testing.T) {
		f := &evalFake{t: t, customPages: []string{customPage("",
			customItem("mine", "mine", "42", "ACCOUNT"),
			customItem("other", "other", "420", "ACCOUNT"),
			customItem("org", "org", "42", "ORGANIZATION"),
			customItem("", "no id", "42", "ACCOUNT"),
		)}}
		got, err := listCustomPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)
		assert.Equal(t, []playgroundEvaluator{{"mine", "mine", "custom", ""}}, got)
	})

	t.Run("no evaluators is an empty list, not null", func(t *testing.T) {
		f := &evalFake{t: t}
		got, err := listCustomPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)
		assert.Equal(t, []playgroundEvaluator{}, got)
	})

	t.Run("names are kept exactly as stored", func(t *testing.T) {
		f := &evalFake{t: t, customPages: []string{customPage("", customItem("a", "yossi1 ", "42", "ACCOUNT"))}}
		got, err := listCustomPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)
		assert.Equal(t, "yossi1 ", got[0].Name)
	})

	t.Run("a cursor that never ends is cut at the page cap", func(t *testing.T) {
		pages := make([]string, maxEntitySearchPages+5)
		for i := range pages {
			pages[i] = customPage("more", customItem(fmt.Sprintf("e%d", i), "x", "42", "ACCOUNT"))
		}
		f := &evalFake{t: t, customPages: pages}
		got, err := listCustomPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)
		assert.Len(t, got, maxEntitySearchPages)
	})
}

func TestEvaluatorsErrors(t *testing.T) {
	for kind, want := range map[string]string{
		"guid":   "failed to look up the managed evaluators config",
		"entity": "failed to read the managed evaluators",
		"custom": "failed to read the custom evaluators",
	} {
		f := defaultEvalFake(t)
		f.failOn = kind
		got, err := listPlaygroundEvaluators(context.Background(), f.run, 42)
		assert.ErrorContains(t, err, want, kind)
		assert.ErrorContains(t, err, kind+" query failed", kind)
		assert.Nil(t, got, "no partial list is returned")
	}
}

func TestEvaluatorsComingSoon(t *testing.T) {
	f := defaultEvalFake(t)
	f.entityJSON = managedJSON(
		managedItem("TOXICITY", true),
		managedItem("FAITHFULNESS", true),
		managedItem("CONTEXTUAL_RELEVANCY", true),
		managedItem("FAITHFULNESS_COPY", true),
	)

	got, err := listManagedPlaygroundEvaluators(context.Background(), f.run, 42)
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

func detailItem(id, step, model, providerType string) string {
	if step == "" {
		step = "null"
	} else {
		step = fmt.Sprintf("%q", step)
	}

	return fmt.Sprintf(`{"id":%q,"lastCompletedStep":%s,"modelConfig":{"model":%q},"providerConfig":{"providerType":%q}}`, id, step, model, providerType)
}

func modelsJSON(ids ...string) string {
	items := make([]string, len(ids))
	for i, id := range ids {
		items[i] = fmt.Sprintf(`{"id":%q,"deprecation":{"expired":false}}`, id)
	}

	return `{"actor":{"aiMonitoring":{"modelsForProvider":{"models":[` + strings.Join(items, ",") + `]}}}}`
}

func TestCustomEvaluatorsWithAnUnavailableModelAreMarkedDeprecated(t *testing.T) {
	f := defaultEvalFake(t)
	f.detailPages = []string{customPage("",
		detailItem("c1", "", "gpt-4o", "OPENAI"),
		detailItem("c2", "", "gpt-3.5-old", "OPENAI"),
	)}
	f.models = map[string]string{"OPENAI": modelsJSON("gpt-4o")}

	got, err := listPlaygroundEvaluators(context.Background(), f.run, 42)
	require.NoError(t, err)

	assert.Equal(t, []playgroundEvaluator{
		{"c1", "Alpha judge", "custom", ""},
		{"c2", "zeta judge", "custom", "deprecated"},
	}, got[3:], "the one whose model is gone says so, the other is untouched")
}

func TestCustomEvaluatorsStillBeingSetUpAreLeftOut(t *testing.T) {
	f := defaultEvalFake(t)
	f.detailPages = []string{customPage("",
		detailItem("c1", "", "gpt-4o", "OPENAI"),
		detailItem("c2", "MODEL_CONFIG", "gpt-4o", "OPENAI"),
	)}
	f.models = map[string]string{"OPENAI": modelsJSON("gpt-4o")}

	got, err := listPlaygroundEvaluators(context.Background(), f.run, 42)
	require.NoError(t, err)

	assert.Equal(t, []playgroundEvaluator{{"c1", "Alpha judge", "custom", ""}}, got[3:])
}

func TestCustomEvaluatorsAreNotMarkedWhenTheModelsCannotBeRead(t *testing.T) {
	t.Run("the evaluator fields are not readable", func(t *testing.T) {
		f := defaultEvalFake(t)
		f.models = map[string]string{"OPENAI": modelsJSON("gpt-4o")}

		got, err := listPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)

		assert.Equal(t, []playgroundEvaluator{{"c1", "Alpha judge", "custom", ""}, {"c2", "zeta judge", "custom", ""}}, got[3:])
	})

	t.Run("the model list is not readable", func(t *testing.T) {
		f := defaultEvalFake(t)
		f.detailPages = []string{customPage("", detailItem("c1", "", "gpt-4o", "OPENAI"), detailItem("c2", "", "old", "OPENAI"))}

		got, err := listPlaygroundEvaluators(context.Background(), f.run, 42)
		require.NoError(t, err)

		assert.Equal(t, []playgroundEvaluator{{"c1", "Alpha judge", "custom", ""}, {"c2", "zeta judge", "custom", ""}}, got[3:], "nothing is marked that cannot be known")
	})
}

func TestACustomEvaluatorWithoutAModelIsLeftAlone(t *testing.T) {
	f := defaultEvalFake(t)
	f.detailPages = []string{customPage("", `{"id":"c1","lastCompletedStep":null,"modelConfig":null,"providerConfig":null}`)}
	f.models = map[string]string{"OPENAI": modelsJSON("gpt-4o")}

	got, err := listPlaygroundEvaluators(context.Background(), f.run, 42)
	require.NoError(t, err)

	assert.Equal(t, "", got[3].Status)
}
