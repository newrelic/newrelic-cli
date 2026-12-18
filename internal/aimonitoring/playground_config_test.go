//go:build unit

package aimonitoring

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
)

const storedPlain = `{
  "variations": [
    {"variationId": "variant_1", "labelName": "Variant A", "providerId": "prov-1", "modelId": "gpt-4o",
     "messages": [{"role": "SYSTEM", "content": "You are <b>kind</b> & helpful"}, {"role": "USER", "content": "Explain {{topic}}"}],
     "params": [{"key": "temperature", "value": "1.0"}, {"key": "maxCompletionTokens", "value": "16384"}]},
    {"variationId": "variant_2", "labelName": "", "providerId": "prov-2", "modelId": "claude-x",
     "messages": [{"role": "USER", "content": "hi"}], "params": []}
  ],
  "inputs": [
    {"inputId": "varset_1", "values": [{"name": "topic", "value": "cats"}], "expectedOutput": "meow", "context": null},
    {"inputId": "varset_2", "values": [{"name": "topic", "value": "dogs"}], "expectedOutput": null, "context": null}
  ],
  "evaluators": ["TOXICITY", "Y3VzdG9t"],
  "dataset": null
}`

func convert(t *testing.T, stored string) (playgroundRunInput, []string) {
	t.Helper()
	in, warnings, err := playgroundRunInputFromStored([]byte(stored))
	require.NoError(t, err)

	return in, warnings
}

func TestPlaygroundConfigFromStored(t *testing.T) {
	in, warnings := convert(t, storedPlain)
	assert.Empty(t, warnings)

	require.Len(t, in.Variations, 2)
	v := in.Variations[0]
	assert.Equal(t, "variant_1", v.VariationID)
	assert.Equal(t, "Variant A", v.LabelName)
	assert.Equal(t, "prov-1", v.ProviderID)
	assert.Equal(t, "gpt-4o", v.ModelID)
	assert.Equal(t, []playgroundRunKV{{"temperature", "1.0"}, {"maxCompletionTokens", "16384"}}, v.ModelParams, "params are renamed and keep their order")
	assert.Equal(t, []playgroundRunMessage{{"SYSTEM", "You are <b>kind</b> & helpful"}, {"USER", "Explain {{topic}}"}}, v.Messages)

	assert.Equal(t, []playgroundRunKV{}, in.Variations[1].ModelParams, "no params is an empty list, not null")

	require.Len(t, in.Inputs, 2)
	assert.Equal(t, "varset_1", in.Inputs[0].InputID)
	assert.Equal(t, []playgroundRunVariable{{"topic", "cats"}}, in.Inputs[0].Values)
	assert.Equal(t, "meow", in.Inputs[0].ExpectedOutput)
	assert.Empty(t, in.Inputs[1].ExpectedOutput)

	assert.Equal(t, []string{"TOXICITY", "Y3VzdG9t"}, in.Evaluators)
	assert.Nil(t, in.Dataset)
}

func TestPlaygroundConfigOutputShape(t *testing.T) {
	in, _ := convert(t, storedPlain)

	data, err := marshalPlaygroundConfig(in)
	require.NoError(t, err)

	var generic map[string]interface{}
	require.NoError(t, json.Unmarshal(data, &generic))

	assert.ElementsMatch(t, []string{"variations", "inputs", "evaluators"}, keysOf(generic), "no dataset, no playgroundEntityGuid")

	variation := generic["variations"].([]interface{})[0].(map[string]interface{})
	assert.ElementsMatch(t, []string{"variationId", "labelName", "providerId", "modelId", "modelParams", "messages"}, keysOf(variation))
	assert.NotContains(t, keysOf(variation), "params", "the stored name is not used")

	// the second variation has no label: the key is left out instead of an empty string
	second := generic["variations"].([]interface{})[1].(map[string]interface{})
	assert.NotContains(t, keysOf(second), "labelName")

	row := generic["inputs"].([]interface{})[0].(map[string]interface{})
	assert.ElementsMatch(t, []string{"inputId", "values", "expectedOutput"}, keysOf(row))
	row2 := generic["inputs"].([]interface{})[1].(map[string]interface{})
	assert.ElementsMatch(t, []string{"inputId", "values"}, keysOf(row2), "null expectedOutput and context are left out")

	assert.Contains(t, string(data), "<b>kind</b> & helpful", "prompts are not HTML-escaped")
	assert.NotContains(t, string(data), "\\u003c", "no escaped < in the output")
	assert.True(t, strings.HasSuffix(string(data), "\n"))
}

func keysOf(m map[string]interface{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}

	return out
}

func TestPlaygroundConfigDatasetRun(t *testing.T) {
	in, warnings := convert(t, `{"variations":[{"variationId":"v1","providerId":"p","modelId":"m","messages":[{"role":"user","content":"{{input}}"}],"params":[]}],
		"inputs":[],"evaluators":[],"dataset":{"datasetEntityGuid":"ds-guid","datasetEntityVersion":"ver-guid","rows":["1","2",3]}}`)

	require.NotNil(t, in.Dataset)
	assert.Equal(t, "ds-guid", in.Dataset.DatasetEntityGuid)
	assert.Equal(t, "ver-guid", in.Dataset.DatasetEntityVersion)
	assert.Equal(t, []string{"1", "2", "3"}, in.Dataset.Rows, "a numeric row id is written as text")
	assert.Equal(t, "USER", in.Variations[0].Messages[0].Role, "roles are upper case, as the mutation expects")
	assert.Equal(t, []playgroundRunInputRow{}, in.Inputs)
	assert.Equal(t, []string{}, in.Evaluators)
	require.Len(t, warnings, 1)
	assert.Contains(t, warnings[0], "dataset")

	data, err := marshalPlaygroundConfig(in)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"inputs": []`)
	assert.Contains(t, string(data), `"evaluators": []`)
	assert.Contains(t, string(data), `"dataset": {`)
}

func TestPlaygroundConfigOlderShapes(t *testing.T) {
	t.Run("params as an object, values as an object, numbers as values", func(t *testing.T) {
		in, _ := convert(t, `{"variations":[{"variationId":"v","providerId":"p","modelId":"m","messages":[],
			"params":{"top_p":0.9,"temperature":"1","stop_sequences":["a","b"]}}],
			"inputs":[{"inputId":"i","values":{"b":2,"a":"x"}}]}`)

		assert.Equal(t, []playgroundRunKV{{"stop_sequences", `["a","b"]`}, {"temperature", "1"}, {"top_p", "0.9"}}, in.Variations[0].ModelParams,
			"keys are sorted, scalars as text, lists as JSON")
		assert.Equal(t, []playgroundRunVariable{{"a", "x"}, {"b", "2"}}, in.Inputs[0].Values)
	})

	t.Run("already called modelParams", func(t *testing.T) {
		in, _ := convert(t, `{"variations":[{"variationId":"v","providerId":"p","modelId":"m","messages":[],"modelParams":[{"key":"k","value":"v"}]}]}`)
		assert.Equal(t, []playgroundRunKV{{"k", "v"}}, in.Variations[0].ModelParams)
	})

	t.Run("fields the mutation does not take are dropped", func(t *testing.T) {
		in, _ := convert(t, `{"playgroundEntityGuid":"G","triggeredByUser":"1","variations":[{"variationId":"v","providerId":"p","modelId":"m","messages":[],"params":[],"extra":1}]}`)
		data, err := marshalPlaygroundConfig(in)
		require.NoError(t, err)
		assert.NotContains(t, string(data), "playgroundEntityGuid")
		assert.NotContains(t, string(data), "triggeredByUser")
		assert.NotContains(t, string(data), "extra")
	})
}

func TestPlaygroundConfigWarnsAboutIncompleteVariations(t *testing.T) {
	_, warnings := convert(t, `{"variations":[{"variationId":"v1","modelId":"m","messages":[],"params":[]}]}`)
	require.Len(t, warnings, 1)
	assert.Contains(t, warnings[0], "variation 1")
}

func TestPlaygroundConfigBadStoredConfigs(t *testing.T) {
	for name, stored := range map[string]string{
		"not json":           `nope`,
		"no variations":      `{"variations":[],"inputs":[]}`,
		"empty object":       `{}`,
		"params of a number": `{"variations":[{"variationId":"v","params":5}]}`,
		"values of a string": `{"variations":[{"variationId":"v","params":[]}],"inputs":[{"inputId":"i","values":"x"}]}`,
	} {
		_, _, err := playgroundRunInputFromStored([]byte(stored))
		assert.Error(t, err, name)
	}
}

func TestRawText(t *testing.T) {
	assert.Equal(t, "", rawText(nil))
	assert.Equal(t, "", rawText(json.RawMessage("null")))
	assert.Equal(t, "a b", rawText(json.RawMessage(`"a b"`)))
	assert.Equal(t, `a"b`, rawText(json.RawMessage(`"a\"b"`)))
	assert.Equal(t, "12", rawText(json.RawMessage("12")))
	assert.Equal(t, "true", rawText(json.RawMessage("true")))
	assert.Equal(t, `{"a":1}`, rawText(json.RawMessage(`{"a":1}`)))
}

// ---------------------------------------------------------------------------
// queries and loading
// ---------------------------------------------------------------------------

func TestPlaygroundConfigQueries(t *testing.T) {
	assert.Equal(t, "SELECT started_at, timestamp FROM PlaygroundRunHistory WHERE run_id = 'abc-1' AND status = 'PENDING' SINCE 365 days ago LIMIT 1",
		playgroundConfigStartQuery("abc-1"))

	q := playgroundConfigWindowQuery("abc-1", 1796028278871)
	assert.Contains(t, q, "WHERE run_id = 'abc-1' AND status = 'PENDING' SINCE 1795941878 UNTIL 1796114678 LIMIT 10")
	assert.Contains(t, q, "blob(nr.blob.chunk.1)")
	assert.Contains(t, q, "blob(nr.blob.chunk.8)")
	assert.NotContains(t, q, "chunk.9")
	assert.Contains(t, q, "nr.bundle.index")
}

type configFake struct {
	t       *testing.T
	start   []nrdb.NRDBResult
	window  []nrdb.NRDBResult
	failOn  string
	queries []string
}

func (f *configFake) run(_ context.Context, q string) ([]nrdb.NRDBResult, error) {
	f.queries = append(f.queries, q)

	switch {
	case strings.Contains(q, "SELECT started_at"):
		if f.failOn == "start" {
			return nil, errors.New("start down")
		}

		return f.start, nil
	case strings.Contains(q, "blob(nr.blob.chunk"):
		if f.failOn == "window" {
			return nil, errors.New("window down")
		}

		return f.window, nil
	}
	f.t.Fatalf("unexpected query: %s", q)

	return nil, nil
}

func startRow() []nrdb.NRDBResult {
	return []nrdb.NRDBResult{{"started_at": float64(1796028278871), "timestamp": float64(1796028278875)}}
}

func TestLoadPlaygroundConfig(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		f := &configFake{t: t, start: startRow(), window: []nrdb.NRDBResult{blobRow("b", "gzip", 1, gzipB64(t, storedPlain))}}
		in, warnings, err := loadPlaygroundConfig(context.Background(), f.run, "run-1")
		require.NoError(t, err)
		assert.Empty(t, warnings)
		assert.Len(t, in.Variations, 2)
		require.Len(t, f.queries, 2)
		assert.Contains(t, f.queries[0], "SINCE 365 days ago", "the start time is looked up a year back")
		assert.Contains(t, f.queries[1], "SINCE 1795941878 UNTIL 1796114678", "the config in a window around it")
	})

	t.Run("config split in two bundles", func(t *testing.T) {
		enc := gzipB64(t, storedPlain)
		half := len(enc) / 2
		f := &configFake{t: t, start: startRow(), window: []nrdb.NRDBResult{blobRow("b", "gzip", 2, enc[half:]), blobRow("b", "gzip", 1, enc[:half])}}
		in, _, err := loadPlaygroundConfig(context.Background(), f.run, "run-1")
		require.NoError(t, err)
		assert.Len(t, in.Variations, 2)
	})

	t.Run("start time from the timestamp when started_at is missing", func(t *testing.T) {
		f := &configFake{t: t, start: []nrdb.NRDBResult{{"timestamp": float64(1796028278875)}}, window: []nrdb.NRDBResult{blobRow("b", "gzip", 1, gzipB64(t, storedPlain))}}
		_, _, err := loadPlaygroundConfig(context.Background(), f.run, "run-1")
		require.NoError(t, err)
	})

	t.Run("unknown run", func(t *testing.T) {
		f := &configFake{t: t}
		_, _, err := loadPlaygroundConfig(context.Background(), f.run, "nope")
		assert.ErrorIs(t, err, errPlaygroundConfigNotFound)
		assert.Len(t, f.queries, 1, "no blob query for a run that does not exist")
	})

	t.Run("run without a stored config", func(t *testing.T) {
		f := &configFake{t: t, start: startRow(), window: []nrdb.NRDBResult{{"run_id": "run-1"}}}
		_, _, err := loadPlaygroundConfig(context.Background(), f.run, "run-1")
		assert.ErrorIs(t, err, errPlaygroundConfigNoBlob)
	})

	t.Run("run without a start time", func(t *testing.T) {
		f := &configFake{t: t, start: []nrdb.NRDBResult{{"x": 1}}}
		_, _, err := loadPlaygroundConfig(context.Background(), f.run, "run-1")
		assert.ErrorContains(t, err, "no start time")
	})

	t.Run("garbage blob", func(t *testing.T) {
		f := &configFake{t: t, start: startRow(), window: []nrdb.NRDBResult{blobRow("b", "gzip", 1, "%%%")}}
		_, _, err := loadPlaygroundConfig(context.Background(), f.run, "run-1")
		assert.ErrorContains(t, err, "decode")
	})

	t.Run("blob that is not a config", func(t *testing.T) {
		f := &configFake{t: t, start: startRow(), window: []nrdb.NRDBResult{blobRow("b", "gzip", 1, gzipB64(t, "[1,2]"))}}
		_, _, err := loadPlaygroundConfig(context.Background(), f.run, "run-1")
		assert.Error(t, err)
	})

	t.Run("query errors", func(t *testing.T) {
		_, _, err := loadPlaygroundConfig(context.Background(), (&configFake{t: t, failOn: "start"}).run, "run-1")
		assert.ErrorContains(t, err, "start down")

		_, _, err = loadPlaygroundConfig(context.Background(), (&configFake{t: t, start: startRow(), failOn: "window"}).run, "run-1")
		assert.ErrorContains(t, err, "window down")
	})

	t.Run("unsafe run id never reaches a query", func(t *testing.T) {
		f := &configFake{t: t}
		_, _, err := loadPlaygroundConfig(context.Background(), f.run, "x' OR 1=1 --")
		assert.ErrorContains(t, err, "invalid --run-id")
		assert.Empty(t, f.queries)
	})
}

// ---------------------------------------------------------------------------
// output file
// ---------------------------------------------------------------------------

func TestWritePlaygroundConfigFile(t *testing.T) {
	in, _ := convert(t, storedPlain)

	t.Run("writes JSON for the owner only", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.json")
		require.NoError(t, writePlaygroundConfigFile(path, in))

		data, err := os.ReadFile(path)
		require.NoError(t, err)

		var back playgroundRunInput
		require.NoError(t, json.Unmarshal(data, &back))
		assert.Equal(t, in, back, "what is written reads back as the same config")

		info, err := os.Stat(path)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	})

	t.Run("never replaces an existing file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.json")
		require.NoError(t, os.WriteFile(path, []byte("my edits"), 0o600))

		err := writePlaygroundConfigFile(path, in)
		assert.ErrorContains(t, err, "already exists")

		data, _ := os.ReadFile(path)
		assert.Equal(t, "my edits", string(data))
	})

	t.Run("missing folder", func(t *testing.T) {
		err := writePlaygroundConfigFile(filepath.Join(t.TempDir(), "no", "such", "dir", "c.json"), in)
		assert.ErrorContains(t, err, "failed to create")
	})
}

// ---------------------------------------------------------------------------
// the command
// ---------------------------------------------------------------------------

func TestAIMonitoringPlaygroundConfigCommand(t *testing.T) {
	assert.Equal(t, "config", cmdPlaygroundConfig.Name())
	assert.Equal(t, cmdPlayground, cmdPlaygroundConfig.Parent())

	testcobra.CheckCobraMetadata(t, cmdPlaygroundConfig)
	testcobra.CheckCobraRequiredFlags(t, cmdPlaygroundConfig, []string{"run-id"})
	assert.NotNil(t, cmdPlaygroundConfig.Flag("output-file"))
}

func TestRunPlaygroundConfigRejectsBadRunIDBeforeAnyRequest(t *testing.T) {
	_, err := runPlaygroundConfig(context.Background(), "x' OR 1=1", "")
	assert.ErrorContains(t, err, "invalid --run-id")
}

func TestPlaygroundConfigYAMLUsesTheSameKeysAsJSON(t *testing.T) {
	// --format YAML prints the config with the repo's YAML printer; the keys must stay the run input's (camelCase).
	in, _ := convert(t, storedPlain)

	out, err := yaml.Marshal(in)
	require.NoError(t, err)

	var back map[string]interface{}
	require.NoError(t, yaml.Unmarshal(out, &back))
	assert.ElementsMatch(t, []string{"variations", "inputs", "evaluators"}, func() []string {
		var k []string
		for key := range back {
			k = append(k, key)
		}

		return k
	}())

	text := string(out)
	for _, key := range []string{"variationId:", "labelName:", "providerId:", "modelId:", "modelParams:", "inputId:", "expectedOutput:"} {
		assert.Contains(t, text, key)
	}
	assert.NotContains(t, text, "variationid")
	assert.NotContains(t, text, "modelparams")
}
