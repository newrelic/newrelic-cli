package aimonitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"
)

const (
	// Runs are looked up this far back, so that old runs are found on accounts that keep their events for longer.
	playgroundConfigLookback = "365 days ago"

	// The stored config is read in a window around the time the run started, as the UI does.
	playgroundConfigWindowSeconds = 24 * 60 * 60
)

// ---------------------------------------------------------------------------
// Output: the playground run input (aiPlaygroundRunPlayground), without playgroundEntityGuid
// ---------------------------------------------------------------------------

type playgroundRunInput struct {
	Variations []playgroundRunVariation `json:"variations" yaml:"variations"`
	Inputs     []playgroundRunInputRow  `json:"inputs" yaml:"inputs"`
	Evaluators []string                 `json:"evaluators" yaml:"evaluators"`
	Dataset    *playgroundRunDataset    `json:"dataset,omitempty" yaml:"dataset,omitempty"`
}

type playgroundRunVariation struct {
	VariationID string                 `json:"variationId" yaml:"variationId"`
	LabelName   string                 `json:"labelName,omitempty" yaml:"labelName,omitempty"`
	ProviderID  string                 `json:"providerId" yaml:"providerId"`
	ModelID     string                 `json:"modelId" yaml:"modelId"`
	ModelParams []playgroundRunKV      `json:"modelParams" yaml:"modelParams"`
	Messages    []playgroundRunMessage `json:"messages" yaml:"messages"`
}

type playgroundRunKV struct {
	Key   string `json:"key" yaml:"key"`
	Value string `json:"value" yaml:"value"`
}

type playgroundRunMessage struct {
	Role    string `json:"role" yaml:"role"`
	Content string `json:"content" yaml:"content"`
}

type playgroundRunInputRow struct {
	InputID        string                  `json:"inputId" yaml:"inputId"`
	Values         []playgroundRunVariable `json:"values" yaml:"values"`
	ExpectedOutput string                  `json:"expectedOutput,omitempty" yaml:"expectedOutput,omitempty"`
	Context        string                  `json:"context,omitempty" yaml:"context,omitempty"`
}

type playgroundRunVariable struct {
	Name  string `json:"name" yaml:"name"`
	Value string `json:"value" yaml:"value"`
}

type playgroundRunDataset struct {
	DatasetEntityGuid    string   `json:"datasetEntityGuid" yaml:"datasetEntityGuid"`
	DatasetEntityVersion string   `json:"datasetEntityVersion,omitempty" yaml:"datasetEntityVersion,omitempty"`
	Rows                 []string `json:"rows" yaml:"rows"`
}

// ---------------------------------------------------------------------------
// Stored config (the blob written with the PENDING run event)
// ---------------------------------------------------------------------------

type playgroundStoredRun struct {
	Variations []struct {
		VariationID string `json:"variationId"`
		LabelName   string `json:"labelName"`
		ProviderID  string `json:"providerId"`
		ModelID     string `json:"modelId"`
		Messages    []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
		// stored as "params"; "modelParams" is accepted too
		Params      json.RawMessage `json:"params"`
		ModelParams json.RawMessage `json:"modelParams"`
	} `json:"variations"`
	Inputs []struct {
		InputID        string          `json:"inputId"`
		Values         json.RawMessage `json:"values"`
		ExpectedOutput json.RawMessage `json:"expectedOutput"`
		Context        json.RawMessage `json:"context"`
	} `json:"inputs"`
	Evaluators []string `json:"evaluators"`
	Dataset    *struct {
		DatasetEntityGuid    string            `json:"datasetEntityGuid"`
		DatasetEntityVersion json.RawMessage   `json:"datasetEntityVersion"`
		Rows                 []json.RawMessage `json:"rows"`
	} `json:"dataset"`
}

// rawText returns a JSON scalar as text: strings as they are, numbers and
// booleans as written, null as "". Arrays and objects are kept as JSON.
func rawText(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}

	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return s
		}
	}

	return string(raw)
}

// keyValuesFromRaw reads a list of {"<keyName>": ..., "<valueName>": ...} or an object {"<key>": value}.
func keyValuesFromRaw(raw json.RawMessage, keyName, valueName string) ([]playgroundRunKV, error) {
	raw = bytes.TrimSpace(raw)
	out := []playgroundRunKV{}

	if len(raw) == 0 || string(raw) == "null" {
		return out, nil
	}

	switch raw[0] {
	case '[':
		var list []map[string]json.RawMessage
		if err := json.Unmarshal(raw, &list); err != nil {
			return nil, err
		}
		for _, item := range list {
			out = append(out, playgroundRunKV{Key: rawText(item[keyName]), Value: rawText(item[valueName])})
		}
	case '{':
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(raw, &obj); err != nil {
			return nil, err
		}
		keys := make([]string, 0, len(obj))
		for k := range obj {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			out = append(out, playgroundRunKV{Key: k, Value: rawText(obj[k])})
		}
	default:
		return nil, fmt.Errorf("expected a list or an object, got %s", string(raw[:1]))
	}

	return out, nil
}

// playgroundRunInputFromStored turns the stored config into the run input and
// returns warnings for anything that would stop the run from being accepted.
func playgroundRunInputFromStored(raw []byte) (playgroundRunInput, []string, error) {
	var stored playgroundStoredRun
	if err := json.Unmarshal(raw, &stored); err != nil {
		return playgroundRunInput{}, nil, fmt.Errorf("stored run config is not valid JSON: %w", err)
	}
	if len(stored.Variations) == 0 {
		return playgroundRunInput{}, nil, errors.New("stored run config has no variations")
	}

	var warnings []string
	out := playgroundRunInput{
		Variations: make([]playgroundRunVariation, 0, len(stored.Variations)),
		Inputs:     make([]playgroundRunInputRow, 0, len(stored.Inputs)),
		Evaluators: append([]string{}, stored.Evaluators...),
	}

	for i, v := range stored.Variations {
		paramsRaw := v.Params
		if len(bytes.TrimSpace(paramsRaw)) == 0 {
			paramsRaw = v.ModelParams
		}
		params, err := keyValuesFromRaw(paramsRaw, "key", "value")
		if err != nil {
			return playgroundRunInput{}, nil, fmt.Errorf("variation %d: model params: %w", i+1, err)
		}

		messages := make([]playgroundRunMessage, 0, len(v.Messages))
		for _, m := range v.Messages {
			messages = append(messages, playgroundRunMessage{Role: strings.ToUpper(m.Role), Content: m.Content})
		}

		if v.VariationID == "" || v.ModelID == "" || v.ProviderID == "" {
			warnings = append(warnings, fmt.Sprintf("variation %d has no variationId, modelId or providerId: the run would be rejected", i+1))
		}

		out.Variations = append(out.Variations, playgroundRunVariation{
			VariationID: v.VariationID,
			LabelName:   v.LabelName,
			ProviderID:  v.ProviderID,
			ModelID:     v.ModelID,
			ModelParams: params,
			Messages:    messages,
		})
	}

	for i, in := range stored.Inputs {
		values, err := keyValuesFromRaw(in.Values, "name", "value")
		if err != nil {
			return playgroundRunInput{}, nil, fmt.Errorf("input %d: values: %w", i+1, err)
		}

		row := playgroundRunInputRow{
			InputID:        in.InputID,
			Values:         make([]playgroundRunVariable, 0, len(values)),
			ExpectedOutput: rawText(in.ExpectedOutput),
			Context:        rawText(in.Context),
		}
		for _, kv := range values {
			row.Values = append(row.Values, playgroundRunVariable{Name: kv.Key, Value: kv.Value})
		}
		out.Inputs = append(out.Inputs, row)
	}

	if stored.Dataset != nil && stored.Dataset.DatasetEntityGuid != "" {
		ds := &playgroundRunDataset{
			DatasetEntityGuid:    stored.Dataset.DatasetEntityGuid,
			DatasetEntityVersion: rawText(stored.Dataset.DatasetEntityVersion),
			Rows:                 make([]string, 0, len(stored.Dataset.Rows)),
		}
		for _, r := range stored.Dataset.Rows {
			ds.Rows = append(ds.Rows, rawText(r))
		}
		out.Dataset = ds

		if len(out.Inputs) == 0 {
			warnings = append(warnings, "this run used a dataset: the rows are listed under dataset.rows and inputs is empty")
		}
	}

	return out, warnings, nil
}

// ---------------------------------------------------------------------------
// Queries
// ---------------------------------------------------------------------------

// runID must already be validated with validatePlaygroundRunID.
func playgroundConfigStartQuery(runID string) string {
	return fmt.Sprintf("SELECT started_at, timestamp FROM PlaygroundRunHistory WHERE run_id = '%s' AND status = 'PENDING' SINCE %s LIMIT 1",
		runID, playgroundConfigLookback)
}

func playgroundConfigWindowQuery(runID string, startedAtMs float64) string {
	startSec := int64(startedAtMs / 1000)

	return fmt.Sprintf("SELECT run_id, blob.id, contentEncoding, nr.bundle.index, nr.bundle.count, nr.blob.chunk.count, %s "+
		"FROM PlaygroundRunHistory WHERE run_id = '%s' AND status = 'PENDING' SINCE %d UNTIL %d LIMIT 10",
		blobChunkColumns(), runID, startSec-playgroundConfigWindowSeconds, startSec+playgroundConfigWindowSeconds)
}

// ---------------------------------------------------------------------------
// Loading
// ---------------------------------------------------------------------------

var errPlaygroundConfigNotFound = errors.New("run not found: no run with this id in the account's stored events (wrong run id, wrong account, or older than the account's data retention)")

var errPlaygroundConfigNoBlob = errors.New("the run was found but its config is not stored with it")

// loadPlaygroundConfig reads the config a run used, as a run input.
// The warnings are about the stored config, not about how it was read.
func loadPlaygroundConfig(ctx context.Context, nrql playgroundNRQLFunc, runID string) (playgroundRunInput, []string, error) {
	if err := validatePlaygroundRunID(runID); err != nil {
		return playgroundRunInput{}, nil, err
	}

	start, err := nrql(ctx, playgroundConfigStartQuery(runID))
	if err != nil {
		return playgroundRunInput{}, nil, fmt.Errorf("failed to look up the run: %w", err)
	}
	if len(start) == 0 {
		return playgroundRunInput{}, nil, errPlaygroundConfigNotFound
	}

	startedAt := rowFloat(start[0], "started_at")
	if startedAt == nil {
		startedAt = rowFloat(start[0], "timestamp")
	}
	if startedAt == nil {
		return playgroundRunInput{}, nil, errors.New("the run has no start time")
	}

	rows, err := nrql(ctx, playgroundConfigWindowQuery(runID, *startedAt))
	if err != nil {
		return playgroundRunInput{}, nil, fmt.Errorf("failed to read the stored run config: %w", err)
	}

	var withBlob []nrdb.NRDBResult
	for _, r := range rows {
		if rowString(r, "blob.id") != "" {
			withBlob = append(withBlob, r)
		}
	}
	if len(withBlob) == 0 {
		return playgroundRunInput{}, nil, errPlaygroundConfigNoBlob
	}

	raw, err := decodeBlobRows(withBlob)
	if err != nil {
		return playgroundRunInput{}, nil, fmt.Errorf("failed to decode the stored run config: %w", err)
	}

	return playgroundRunInputFromStored(raw)
}

// ---------------------------------------------------------------------------
// Output file
// ---------------------------------------------------------------------------

func marshalPlaygroundConfig(in playgroundRunInput) ([]byte, error) {
	var buf bytes.Buffer

	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // prompts contain <, > and &
	enc.SetIndent("", "  ")
	if err := enc.Encode(in); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// writePlaygroundConfigFile writes the config as JSON for the owner only (it holds the run's prompts and
// input values). It never replaces a file that already exists.
func writePlaygroundConfigFile(path string, in playgroundRunInput) error {
	data, err := marshalPlaygroundConfig(in)
	if err != nil {
		return fmt.Errorf("failed to encode the config: %w", err)
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%s already exists: remove it or choose another --output-file", path)
		}

		return fmt.Errorf("failed to create %s: %w", path, err)
	}

	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(path)

		return fmt.Errorf("failed to write %s: %w", path, err)
	}

	if err := f.Close(); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}

	return nil
}
