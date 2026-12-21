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

	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"

	"github.com/newrelic/newrelic-cli/internal/client"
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

// The playground entity is created with a hand-written call: entityManagementCreateAiPlayground is not in the
// schema a customer API key sees, so newrelic-client-go cannot offer it. The run itself and the search for the
// playground entity go through the client (see clientRunAPI).
const playgroundEntityCreateMutation = `mutation($entity: EntityManagementAiPlaygroundEntityCreateInput!) {
  entityManagementCreateAiPlayground(aiPlaygroundEntity: $entity) { entity { id } }
}`

type playgroundEntityCreateResponse struct {
	EntityManagementCreateAiPlayground struct {
		Entity struct {
			ID string `json:"id"`
		} `json:"entity"`
	} `json:"entityManagementCreateAiPlayground"`
}

// errPlaygroundCannotCreate is what "run" says when the account has no playground yet and the API key cannot
// create one.
var errPlaygroundCannotCreate = errors.New("your account has no playground yet, and creating one isn't available for your API key. " +
	"Open the AI Monitoring playground in the New Relic UI once to create it, then run this again")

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

// toClientRunInput is the run input the client sends: the run input plus the playground entity.
func toClientRunInput(in playgroundRunInput, entityGUID string) aimonitoring.AiPlaygroundRunPlaygroundInput {
	run := aimonitoring.AiPlaygroundRunPlaygroundInput{
		PlaygroundEntityGUID: entityGUID,
		// The service needs the list (the playground page sends an empty one), so it is never null.
		Evaluators: append([]string{}, in.Evaluators...),
	}

	for _, v := range in.Variations {
		variation := aimonitoring.AiPlaygroundPlaygroundVariationInput{
			VariationId: v.VariationID,
			LabelName:   v.LabelName,
			ProviderId:  v.ProviderID,
			ModelId:     v.ModelID,
		}

		for _, p := range v.ModelParams {
			variation.ModelParams = append(variation.ModelParams, aimonitoring.AiPlaygroundPlaygroundModelParam{Key: p.Key, Value: p.Value})
		}

		for _, m := range v.Messages {
			variation.Messages = append(variation.Messages, aimonitoring.AiPlaygroundPlaygroundMessageInput{
				Role:    aimonitoring.AiPlaygroundPlaygroundMessageRole(m.Role),
				Content: m.Content,
			})
		}

		run.Variations = append(run.Variations, variation)
	}

	for _, row := range in.Inputs {
		input := aimonitoring.AiPlaygroundPlaygroundInputRow{InputId: row.InputID, ExpectedOutput: row.ExpectedOutput, Context: row.Context}

		for _, v := range row.Values {
			input.Values = append(input.Values, aimonitoring.AiPlaygroundPlaygroundVariableValue{Name: v.Name, Value: v.Value})
		}

		run.Inputs = append(run.Inputs, input)
	}

	// A run without a dataset leaves the field out: it is a pointer for that reason.
	if in.Dataset != nil {
		run.Dataset = &aimonitoring.AiPlaygroundPlaygroundDatasetInput{
			DatasetEntityGUID:    in.Dataset.DatasetEntityGuid,
			DatasetEntityVersion: in.Dataset.DatasetEntityVersion,
			Rows:                 append([]string{}, in.Dataset.Rows...),
		}
	}

	return run
}

// ---------------------------------------------------------------------------
// The playground entity and the run itself
// ---------------------------------------------------------------------------

// playgroundEntityName is the name the UI gives the account's playground entity per user.
func playgroundEntityName(userID int64, accountID int) string {
	return fmt.Sprintf("%d:%d:defaultconfig", userID, accountID)
}

// playgroundRunAPI is what starting a run needs from New Relic. The real one calls newrelic-client-go (and one
// hand-written call to create the playground); a test answers it itself.
type playgroundRunAPI interface {
	// SearchPlaygrounds reads one page of the AI_PLAYGROUND entities the API key can see.
	SearchPlaygrounds(ctx context.Context, cursor *string) (*aimonitoring.AiPlaygroundEntitySearchResult, error)
	// CreatePlayground creates the user's playground entity in the account and returns its id.
	CreatePlayground(ctx context.Context, accountID int, userID int64) (string, error)
	// StartRun starts the run and returns its run id.
	StartRun(ctx context.Context, run aimonitoring.AiPlaygroundRunPlaygroundInput) (string, error)
}

// clientRunAPI is the playgroundRunAPI that calls newrelic-client-go.
type clientRunAPI struct{}

func (clientRunAPI) SearchPlaygrounds(ctx context.Context, cursor *string) (*aimonitoring.AiPlaygroundEntitySearchResult, error) {
	return client.NRClient.AIMonitoring.GetAiPlaygroundEntitySearchWithContext(ctx, cursor)
}

func (clientRunAPI) CreatePlayground(ctx context.Context, accountID int, userID int64) (string, error) {
	return createPlaygroundEntity(ctx, playgroundClientGraph, accountID, userID)
}

func (clientRunAPI) StartRun(ctx context.Context, run aimonitoring.AiPlaygroundRunPlaygroundInput) (string, error) {
	vars, err := runPlaygroundVariables(run)
	if err != nil {
		return "", err
	}

	var resp struct {
		Result struct {
			RunID string `json:"runId"`
		} `json:"aiPlaygroundRunPlayground"`
	}

	if err := playgroundClientGraph(ctx, aimonitoring.AiPlaygroundRunPlaygroundMutation, vars, &resp); err != nil {
		return "", err
	}

	return resp.Result.RunID, nil
}

// runPlaygroundVariables builds the variables of the run mutation from the client's run input.
//
// The service declares several lists as required and non-null ([X!]!), but the client's generated types
// carry `omitempty` on them, so an empty list is dropped and the service answers "found null". The
// common case is a variant with no model parameters (the default settings). The required lists are put
// back as empty lists here instead of being left out.
func runPlaygroundVariables(run aimonitoring.AiPlaygroundRunPlaygroundInput) (map[string]interface{}, error) {
	raw, err := json.Marshal(run)
	if err != nil {
		return nil, fmt.Errorf("failed to encode the run: %w", err)
	}

	var doc map[string]interface{}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("failed to encode the run: %w", err)
	}

	ensureList(doc, "variations")
	ensureList(doc, "evaluators")

	for _, v := range listOfObjects(doc["variations"]) {
		ensureList(v, "messages")
		ensureList(v, "modelParams")
	}

	for _, in := range listOfObjects(doc["inputs"]) {
		ensureList(in, "values")
	}

	if ds, ok := doc["dataset"].(map[string]interface{}); ok {
		ensureList(ds, "rows")
	}

	return map[string]interface{}{"run": doc}, nil
}

// ensureList makes sure the key holds a list, an empty one when it was left out.
func ensureList(obj map[string]interface{}, key string) {
	if _, ok := obj[key].([]interface{}); !ok {
		obj[key] = []interface{}{}
	}
}

func listOfObjects(v interface{}) []map[string]interface{} {
	items, _ := v.([]interface{})
	out := make([]map[string]interface{}, 0, len(items))

	for _, it := range items {
		if m, ok := it.(map[string]interface{}); ok {
			out = append(out, m)
		}
	}

	return out
}

// findPlaygroundEntity returns the id of the user's playground entity in the account, or "" if there is none.
func findPlaygroundEntity(ctx context.Context, api playgroundRunAPI, accountID int, userID int64) (string, error) {
	name := playgroundEntityName(userID, accountID)
	scopeID := fmt.Sprintf("%d", accountID)

	var cursor *string

	for page := 0; page < maxEntitySearchPages; page++ {
		search, err := api.SearchPlaygrounds(ctx, cursor)
		if err != nil {
			return "", fmt.Errorf("failed to look up the playground entity: %w", err)
		}

		for _, e := range search.Entities {
			if e.Name == name && e.Scope.Type == aimonitoring.EntityManagementEntityScopeTypes.ACCOUNT && e.Scope.ID == scopeID && e.ID != "" {
				return e.ID, nil
			}
		}

		if search.NextCursor == "" {
			return "", nil
		}

		next := search.NextCursor
		cursor = &next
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
		if isPlaygroundCreateNotAvailableError(err) {
			return "", errPlaygroundCannotCreate
		}

		return "", fmt.Errorf("failed to create the playground entity: %w", err)
	}

	id := resp.EntityManagementCreateAiPlayground.Entity.ID
	if id == "" {
		return "", errors.New("creating the playground entity returned no id")
	}

	return id, nil
}

// isPlaygroundCreateNotAvailableError says whether NerdGraph refused the create call only because the API key
// cannot see it: the field ("Cannot query field ...") or its input type ("Unknown type ...").
func isPlaygroundCreateNotAvailableError(err error) bool {
	return isFieldNotReadableError(err) || (err != nil && strings.Contains(err.Error(), `Unknown type "EntityManagementAiPlayground`))
}

// getOrCreatePlaygroundEntity finds the user's playground entity, and creates it when the account has none.
func getOrCreatePlaygroundEntity(ctx context.Context, api playgroundRunAPI, accountID int, userID int64) (string, error) {
	id, err := findPlaygroundEntity(ctx, api, accountID, userID)
	if err != nil || id != "" {
		return id, err
	}

	return api.CreatePlayground(ctx, accountID, userID)
}

// startPlaygroundRun starts the run and returns its run id.
func startPlaygroundRun(ctx context.Context, api playgroundRunAPI, in playgroundRunInput, entityGUID string) (string, error) {
	runID, err := api.StartRun(ctx, toClientRunInput(in, entityGUID))
	if err != nil {
		return "", fmt.Errorf("failed to start the run: %w", err)
	}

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
