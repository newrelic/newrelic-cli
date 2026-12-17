package aimonitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"gopkg.in/yaml.v2"
)

// Limits of the playground UI (nerdlets/home/constants.ts). The service
// enforces its own limits; checking here gives an error before anything is sent.
const (
	playgroundMaxVariants          = 5
	playgroundMaxInputs            = 5
	playgroundMaxBlocksPerVariant  = 11
	playgroundMaxBlockChars        = 40_000
	playgroundMaxVariantLabelChars = 100

	// After a run is started, its stored config can take a moment to appear in NRDB.
	playgroundRunMetaRetryDelay = 2 * time.Second
)

var playgroundMessageRoles = map[string]bool{"SYSTEM": true, "USER": true, "ASSISTANT": true}

// ---------------------------------------------------------------------------
// Queries and mutations (the ones the playground UI uses)
// ---------------------------------------------------------------------------

// The mutation is stitched into NerdGraph under the AiPlayground namespace.
// The argument is named "run", not "input".
const playgroundRunMutation = `mutation($run: AiPlaygroundRunPlaygroundInput!) {
  aiPlaygroundRunPlayground(run: $run) { runId }
}`

const playgroundEntitySearchQuery = `query($cursor: String) { actor { entityManagement {
  entitySearch(query: "type = 'AI_PLAYGROUND'", cursor: $cursor) {
    nextCursor
    entities { id name ... on EntityManagementAiPlaygroundEntity { scope { id type } } }
  }
} } }`

const playgroundEntityCreateMutation = `mutation($entity: EntityManagementAiPlaygroundEntityCreateInput!) {
  entityManagementCreateAiPlayground(aiPlaygroundEntity: $entity) { entity { id } }
}`

type playgroundRunMutationResponse struct {
	AiPlaygroundRunPlayground struct {
		RunID string `json:"runId"`
	} `json:"aiPlaygroundRunPlayground"`
}

type playgroundEntitySearchResponse struct {
	Actor struct {
		EntityManagement struct {
			EntitySearch struct {
				NextCursor string `json:"nextCursor"`
				Entities   []struct {
					ID    string `json:"id"`
					Name  string `json:"name"`
					Scope struct {
						ID   string `json:"id"`
						Type string `json:"type"`
					} `json:"scope"`
				} `json:"entities"`
			} `json:"entitySearch"`
		} `json:"entityManagement"`
	} `json:"actor"`
}

type playgroundEntityCreateResponse struct {
	EntityManagementCreateAiPlayground struct {
		Entity struct {
			ID string `json:"id"`
		} `json:"entity"`
	} `json:"entityManagementCreateAiPlayground"`
}

// playgroundStartedRun is what "run" prints when it does not wait.
type playgroundStartedRun struct {
	RunID string `json:"runId"`
}

// ---------------------------------------------------------------------------
// Reading and checking the run file
// ---------------------------------------------------------------------------

// parsePlaygroundRunFile reads a run input written as JSON or YAML, the
// format printed by "playground config".
func parsePlaygroundRunFile(data []byte) (playgroundRunInput, error) {
	var in playgroundRunInput

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return in, errors.New("the run file is empty")
	}

	if trimmed[0] == '{' {
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.DisallowUnknownFields()

		if err := dec.Decode(&in); err != nil {
			return in, fmt.Errorf("the run file is not valid: %w", err)
		}

		return in, nil
	}

	if err := yaml.UnmarshalStrict(trimmed, &in); err != nil {
		return in, fmt.Errorf("the run file is not valid: %w", err)
	}

	return in, nil
}

// normalizePlaygroundRunInput fills in what the file may leave out (ids,
// lower-case roles, blank evaluators) and returns a copy; the input is not modified.
func normalizePlaygroundRunInput(in playgroundRunInput) playgroundRunInput {
	out := playgroundRunInput{Dataset: in.Dataset}

	for i, v := range in.Variations {
		v.VariationID = strings.TrimSpace(v.VariationID)
		if v.VariationID == "" {
			v.VariationID = fmt.Sprintf("variant_%d", i+1)
		}

		v.ProviderID = strings.TrimSpace(v.ProviderID)
		v.ModelID = strings.TrimSpace(v.ModelID)

		msgs := make([]playgroundRunMessage, len(v.Messages))
		for j, m := range v.Messages {
			msgs[j] = playgroundRunMessage{Role: strings.ToUpper(strings.TrimSpace(m.Role)), Content: m.Content}
		}

		v.Messages = msgs
		if v.ModelParams == nil {
			v.ModelParams = []playgroundRunKV{}
		}

		out.Variations = append(out.Variations, v)
	}

	for i, row := range in.Inputs {
		row.InputID = strings.TrimSpace(row.InputID)
		if row.InputID == "" {
			row.InputID = fmt.Sprintf("input_%d", i+1)
		}

		if row.Values == nil {
			row.Values = []playgroundRunVariable{}
		}

		out.Inputs = append(out.Inputs, row)
	}

	seen := map[string]bool{}

	for _, e := range in.Evaluators {
		e = strings.TrimSpace(e)
		if e != "" && !seen[e] {
			seen[e] = true
			out.Evaluators = append(out.Evaluators, e)
		}
	}

	return out
}

// validatePlaygroundRunInput checks a normalized run input against the limits
// of the playground UI. It returns the first problem found.
func validatePlaygroundRunInput(in playgroundRunInput) error {
	if len(in.Variations) == 0 {
		return errors.New("the run file needs at least one variation")
	}

	if len(in.Variations) > playgroundMaxVariants {
		return fmt.Errorf("a run can have at most %d variations, the file has %d", playgroundMaxVariants, len(in.Variations))
	}

	if len(in.Inputs) > playgroundMaxInputs {
		return fmt.Errorf("a run can have at most %d inputs, the file has %d", playgroundMaxInputs, len(in.Inputs))
	}

	ids := map[string]bool{}
	usesPlaceholders := false

	for i, v := range in.Variations {
		uses, err := validateRunVariation(i, v, ids)
		if err != nil {
			return err
		}

		usesPlaceholders = usesPlaceholders || uses
	}

	inputIDs := map[string]bool{}

	for i, row := range in.Inputs {
		if inputIDs[row.InputID] {
			return fmt.Errorf("input %d: the inputId %q is used twice", i+1, row.InputID)
		}

		inputIDs[row.InputID] = true
	}

	if in.Dataset != nil {
		if err := validateRunDataset(*in.Dataset); err != nil {
			return err
		}

		// The service takes typed inputs as the run's rows and then does not read the dataset's rows at all.
		if len(in.Inputs) > 0 {
			return errors.New("the run has both inputs and a dataset: the service would use only the inputs and ignore the dataset's rows, so keep one of them")
		}
	}

	if usesPlaceholders && len(in.Inputs) == 0 && in.Dataset == nil {
		return errors.New("the messages use {{placeholders}} but the file has no inputs or dataset to fill them")
	}

	return validateRunInputCoverage(in)
}

// validateRunVariation checks one variation and says whether any of its messages uses a {{placeholder}}.
// ids holds the variation ids seen so far.
func validateRunVariation(i int, v playgroundRunVariation, ids map[string]bool) (bool, error) {
	where := fmt.Sprintf("variation %d (%s)", i+1, v.VariationID)

	if ids[v.VariationID] {
		return false, fmt.Errorf("%s: the variationId is used twice", where)
	}

	ids[v.VariationID] = true

	if v.ProviderID == "" {
		return false, fmt.Errorf("%s: providerId is required", where)
	}

	if v.ModelID == "" {
		return false, fmt.Errorf("%s: modelId is required", where)
	}

	if utf16Len(v.LabelName) > playgroundMaxVariantLabelChars {
		return false, fmt.Errorf("%s: labelName is longer than %d characters", where, playgroundMaxVariantLabelChars)
	}

	if len(v.Messages) == 0 || len(v.Messages) > playgroundMaxBlocksPerVariant {
		return false, fmt.Errorf("%s: needs between 1 and %d messages, has %d", where, playgroundMaxBlocksPerVariant, len(v.Messages))
	}

	uses, err := validateRunMessages(where, v.Messages)
	if err != nil {
		return false, err
	}

	for _, p := range v.ModelParams {
		if strings.TrimSpace(p.Key) == "" {
			return false, fmt.Errorf("%s: a modelParams entry has no key", where)
		}
	}

	return uses, nil
}

// validateRunMessages checks the messages of one variation and says whether any uses a {{placeholder}}.
func validateRunMessages(where string, messages []playgroundRunMessage) (bool, error) {
	hasUser := false
	uses := false

	for j, m := range messages {
		if !playgroundMessageRoles[m.Role] {
			return false, fmt.Errorf("%s: message %d has the role %q, use SYSTEM, USER or ASSISTANT", where, j+1, m.Role)
		}

		if m.Role == "USER" {
			hasUser = true
		}

		if strings.TrimSpace(m.Content) == "" {
			return false, fmt.Errorf("%s: message %d is empty", where, j+1)
		}

		if utf16Len(m.Content) > playgroundMaxBlockChars {
			return false, fmt.Errorf("%s: message %d is longer than %d characters", where, j+1, playgroundMaxBlockChars)
		}

		if playgroundVariablePattern.MatchString(m.Content) {
			uses = true
		}
	}

	if !hasUser {
		return false, fmt.Errorf("%s: needs at least one USER message", where)
	}

	return uses, nil
}

// validateRunInputCoverage checks that every input has a value for every {{placeholder}} the messages use. The
// service leaves a placeholder as it is in the prompt when a row has no value for it.
func validateRunInputCoverage(in playgroundRunInput) error {
	if len(in.Inputs) == 0 {
		return nil
	}

	for name := range promptVariableSet(in.Variations) {
		for _, row := range in.Inputs {
			found := false

			for _, v := range row.Values {
				if v.Name == name {
					found = true

					break
				}
			}

			if !found {
				return fmt.Errorf("a message uses {{%s}} but input %q has no value for it", name, row.InputID)
			}
		}
	}

	return nil
}

// playgroundRunVariables is the "run" variable of the mutation: the run input plus the playground entity.
func playgroundRunVariables(in playgroundRunInput, entityGUID string) (map[string]interface{}, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, fmt.Errorf("failed to encode the run: %w", err)
	}

	run := map[string]interface{}{}
	if err := json.Unmarshal(raw, &run); err != nil {
		return nil, fmt.Errorf("failed to encode the run: %w", err)
	}

	run["playgroundEntityGuid"] = entityGUID

	if len(in.Evaluators) == 0 {
		delete(run, "evaluators")
	}

	if len(in.Inputs) == 0 {
		delete(run, "inputs")
	}

	return run, nil
}

// ---------------------------------------------------------------------------
// The playground entity and the run itself
// ---------------------------------------------------------------------------

// playgroundEntityName is the name the UI gives the account's playground entity per user.
func playgroundEntityName(userID int64, accountID int) string {
	return fmt.Sprintf("%d:%d:defaultconfig", userID, accountID)
}

// findPlaygroundEntity returns the id of the user's playground entity in the account, or "" if there is none.
func findPlaygroundEntity(ctx context.Context, graph playgroundGraphFunc, accountID int, userID int64) (string, error) {
	name := playgroundEntityName(userID, accountID)
	scopeID := fmt.Sprintf("%d", accountID)

	var cursor interface{}

	for page := 0; page < maxEntitySearchPages; page++ {
		var resp playgroundEntitySearchResponse

		if err := graph(ctx, playgroundEntitySearchQuery, map[string]interface{}{"cursor": cursor}, &resp); err != nil {
			return "", fmt.Errorf("failed to look up the playground entity: %w", err)
		}

		search := resp.Actor.EntityManagement.EntitySearch
		for _, e := range search.Entities {
			if e.Name == name && e.Scope.Type == "ACCOUNT" && e.Scope.ID == scopeID && e.ID != "" {
				return e.ID, nil
			}
		}

		if search.NextCursor == "" {
			return "", nil
		}

		cursor = search.NextCursor
	}

	// Not finding the entity because the search stopped early would create a second one and split the run history.
	return "", fmt.Errorf("the playground entities could not all be searched (%d pages): not creating another one", maxEntitySearchPages)
}

// createPlaygroundEntity creates the user's playground entity in the account and returns its id.
func createPlaygroundEntity(ctx context.Context, graph playgroundGraphFunc, accountID int, userID int64) (string, error) {
	vars := map[string]interface{}{"entity": map[string]interface{}{
		"name":         playgroundEntityName(userID, accountID),
		"description":  "",
		"scope":        map[string]interface{}{"id": fmt.Sprintf("%d", accountID), "type": "ACCOUNT"},
		"tags":         map[string]interface{}{"key": "", "values": ""},
		"versionCount": 0,
	}}

	var resp playgroundEntityCreateResponse
	if err := graph(ctx, playgroundEntityCreateMutation, vars, &resp); err != nil {
		return "", fmt.Errorf("failed to create the playground entity: %w", err)
	}

	id := resp.EntityManagementCreateAiPlayground.Entity.ID
	if id == "" {
		return "", errors.New("creating the playground entity returned no id")
	}

	return id, nil
}

// getOrCreatePlaygroundEntity finds the user's playground entity, and creates it when the account has none.
func getOrCreatePlaygroundEntity(ctx context.Context, graph playgroundGraphFunc, accountID int, userID int64) (string, error) {
	id, err := findPlaygroundEntity(ctx, graph, accountID, userID)
	if err != nil || id != "" {
		return id, err
	}

	return createPlaygroundEntity(ctx, graph, accountID, userID)
}

// startPlaygroundRun starts the run and returns its run id.
func startPlaygroundRun(ctx context.Context, graph playgroundGraphFunc, in playgroundRunInput, entityGUID string) (string, error) {
	run, err := playgroundRunVariables(in, entityGUID)
	if err != nil {
		return "", err
	}

	var resp playgroundRunMutationResponse
	if err := graph(ctx, playgroundRunMutation, map[string]interface{}{"run": run}, &resp); err != nil {
		return "", fmt.Errorf("failed to start the run: %w", err)
	}

	runID := resp.AiPlaygroundRunPlayground.RunID
	if runID == "" {
		return "", errors.New("the run was accepted but no run id was returned")
	}

	return runID, nil
}

// loadStartedRunMeta reads the stored config of a run that was just started.
// The config is written a moment after the run starts, so "not found" is retried until the deadline.
func loadStartedRunMeta(ctx context.Context, nrql playgroundNRQLFunc, runID string, timeout time.Duration, opts playgroundPollOptions) (playgroundRunMeta, error) {
	if opts.sleep == nil {
		opts.sleep = sleepContext
	}

	if opts.now == nil {
		opts.now = time.Now
	}

	deadline := opts.now().Add(timeout)

	for {
		meta, err := loadPlaygroundRunMeta(ctx, nrql, runID)
		if !errors.Is(err, errPlaygroundRunNotFound) {
			return meta, err
		}

		if !opts.now().Add(playgroundRunMetaRetryDelay).Before(deadline) {
			return meta, err
		}

		if sleepErr := opts.sleep(ctx, playgroundRunMetaRetryDelay); sleepErr != nil {
			return meta, sleepErr
		}
	}
}

// utf16Len counts a text the way the service and the playground UI do: in UTF-16 units, so a character
// outside the basic plane (an emoji, for example) counts as two.
func utf16Len(s string) int { return len(utf16.Encode([]rune(s))) }

// validateRunDataset checks the dataset reference of a run the way the service reads it: the dataset and its
// version are required, and 1 to 5 rows are 0-based positions in the version, each once.
func validateRunDataset(ds playgroundRunDataset) error {
	if strings.TrimSpace(ds.DatasetEntityGuid) == "" {
		return errors.New("dataset: datasetEntityGuid is required")
	}

	if strings.TrimSpace(ds.DatasetEntityVersion) == "" {
		return errors.New("dataset: datasetEntityVersion is required (the id of the dataset's version, as listed by dataset-version list)")
	}

	if len(ds.Rows) == 0 {
		return errors.New("dataset: rows needs at least one row position")
	}

	if len(ds.Rows) > playgroundMaxDatasetRows {
		return fmt.Errorf("dataset: a run can use at most %d rows, the file lists %d", playgroundMaxDatasetRows, len(ds.Rows))
	}

	seen := map[int]bool{}

	for i, r := range ds.Rows {
		n, err := strconv.Atoi(strings.TrimSpace(r))
		if err != nil || n < 0 {
			return fmt.Errorf("dataset: rows[%d] %q is not a row position: use a whole number from 0 (0 is the first row of the version)", i, r)
		}

		if seen[n] {
			return fmt.Errorf("dataset: rows[%d] repeats row %d", i, n)
		}

		seen[n] = true
	}

	return nil
}
