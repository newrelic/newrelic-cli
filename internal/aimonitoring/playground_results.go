package aimonitoring

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"
)

const (
	// The service keeps the first 4096 characters of a long response in the
	// event and stores the rest as a blob (TruncateAndBlobStrategy).
	playgroundResponseInlineMax = 4096

	// The playground UI reads blob chunks 1..8 and so do we.
	playgroundMaxBlobChunks = 8

	playgroundDefaultTimeout = 3 * time.Minute

	// consecutive NRQL failures tolerated while polling before giving up.
	playgroundMaxPollErrors = 3

	playgroundSince = "SINCE 30 days ago"

	// NRQL allows at most 20 rows in a query that selects blob() columns.
	// Blobs are read in batches of 10 ids so that a blob split in two bundles still fits.
	playgroundBlobQueryLimit = 20
	playgroundBlobBatchSize  = 10
)

// Run states reported in the output.
const (
	playgroundStateRunning  = "running"
	playgroundStateComplete = "complete"
	playgroundStateFailed   = "failed"
	playgroundStateTimedOut = "timed_out"
)

// Statuses of a single completion or evaluation.
const (
	playgroundStatusSuccess = "success"
	playgroundStatusFailed  = "failed"
	playgroundStatusPending = "pending"
	playgroundStatusMissing = "missing"
)

// Run ids are UUIDs. Anything outside this set is rejected before it can reach NRQL.
var playgroundRunIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// Blob ids are base64 text. Anything else is never put into a query.
var playgroundBlobIDPattern = regexp.MustCompile(`^[A-Za-z0-9+/=_-]{1,512}$`)

// playgroundBackoff is the delay between polls: 2s, 3s, 4.5s, 6.75s, then 10s.
var playgroundBackoff = []time.Duration{
	2 * time.Second,
	3 * time.Second,
	4500 * time.Millisecond,
	6750 * time.Millisecond,
	10 * time.Second,
}

func playgroundDelay(attempt int) time.Duration {
	if attempt >= len(playgroundBackoff) {
		return playgroundBackoff[len(playgroundBackoff)-1]
	}

	return playgroundBackoff[attempt]
}

// ---------------------------------------------------------------------------
// Output types
// ---------------------------------------------------------------------------

type playgroundResults struct {
	RunID     string             `json:"runId"`
	State     string             `json:"state"`
	RunStatus string             `json:"runStatus"`
	StartedAt string             `json:"startedAt,omitempty"`
	Results   []playgroundResult `json:"results"`
}

// playgroundResult is one completion: one variation run against one input.
type playgroundResult struct {
	VariationID       string                 `json:"variationId"`
	Label             string                 `json:"label,omitempty"`
	Model             string                 `json:"model,omitempty"`
	InputID           string                 `json:"inputId,omitempty"`
	Status            string                 `json:"status"`
	Response          *string                `json:"response,omitempty"`
	ResponseTruncated bool                   `json:"responseTruncated,omitempty"`
	LatencyMs         *float64               `json:"latencyMs,omitempty"`
	PromptTokens      *float64               `json:"promptTokens,omitempty"`
	CompletionTokens  *float64               `json:"completionTokens,omitempty"`
	Error             string                 `json:"error,omitempty"`
	Evaluations       []playgroundEvaluation `json:"evaluations,omitempty"`
}

type playgroundEvaluation struct {
	Evaluator string   `json:"evaluator"`
	ID        string   `json:"id"`
	Status    string   `json:"status"`
	Score     *float64 `json:"score,omitempty"`
	Passed    *bool    `json:"passed,omitempty"`
	Threshold *float64 `json:"threshold,omitempty"`
	Error     string   `json:"error,omitempty"`
}

// filterPlaygroundResults keeps only the part of every completion the caller asked for.
//
// llm keeps what the model produced: the response, latency and token counts.
// evaluator keeps what the evaluators said about it: their scores and verdicts.
// The variation, input, status and error stay in both, so each entry can still be
// told apart. With neither or both set, everything is kept.
func filterPlaygroundResults(res playgroundResults, llm, evaluator bool) playgroundResults {
	if llm == evaluator {
		return res
	}

	filtered := make([]playgroundResult, len(res.Results))

	for i, r := range res.Results {
		if llm {
			r.Evaluations = nil
		} else {
			r.Response = nil
			r.ResponseTruncated = false
			r.LatencyMs = nil
			r.PromptTokens = nil
			r.CompletionTokens = nil
		}

		filtered[i] = r
	}

	res.Results = filtered

	return res
}

// ---------------------------------------------------------------------------
// Stored run config (the blob written with the PENDING run event)
// ---------------------------------------------------------------------------

type playgroundStoredConfig struct {
	Variations []struct {
		VariationID string `json:"variationId"`
		LabelName   string `json:"labelName"`
		ModelID     string `json:"modelId"`
	} `json:"variations"`
	Inputs []struct {
		InputID string `json:"inputId"`
	} `json:"inputs"`
	Evaluators []string `json:"evaluators"`
	Dataset    *struct {
		Rows []string `json:"rows"`
	} `json:"dataset"`
}

// playgroundRunMeta is what a run is expected to produce.
type playgroundRunMeta struct {
	runID              string
	variants           []playgroundVariantMeta
	inputIDs           []string
	expectedInputCount int // dataset runs store no inputs; the rows come from the dataset
	evaluators         []string
}

type playgroundVariantMeta struct {
	id    string
	label string
	model string
}

func metaFromStoredConfig(runID string, cfg playgroundStoredConfig) playgroundRunMeta {
	meta := playgroundRunMeta{runID: runID, evaluators: cfg.Evaluators}

	for _, v := range cfg.Variations {
		meta.variants = append(meta.variants, playgroundVariantMeta{id: v.VariationID, label: v.LabelName, model: v.ModelID})
	}
	for _, in := range cfg.Inputs {
		meta.inputIDs = append(meta.inputIDs, in.InputID)
	}
	if cfg.Dataset != nil {
		meta.expectedInputCount = len(cfg.Dataset.Rows)
	}

	return meta
}

// ---------------------------------------------------------------------------
// NRQL
// ---------------------------------------------------------------------------

type playgroundNRQLFunc func(ctx context.Context, query string) ([]nrdb.NRDBResult, error)

func validatePlaygroundRunID(runID string) error {
	if !playgroundRunIDPattern.MatchString(runID) {
		return fmt.Errorf("invalid --run-id %q: only letters, digits, '-' and '_' are allowed", runID)
	}

	return nil
}

func blobChunkColumns() string {
	cols := make([]string, playgroundMaxBlobChunks)
	for i := range cols {
		cols[i] = fmt.Sprintf("blob(nr.blob.chunk.%d)", i+1)
	}

	return strings.Join(cols, ", ")
}

// runID must already be validated with validatePlaygroundRunID.
func playgroundConfigQuery(runID string) string {
	return fmt.Sprintf("SELECT run_id, blob.id, contentEncoding, nr.bundle.index, nr.bundle.count, nr.blob.chunk.count, %s "+
		"FROM PlaygroundRunHistory WHERE run_id = '%s' AND status = 'PENDING' %s LIMIT 10", blobChunkColumns(), runID, playgroundSince)
}

func playgroundStatusQuery(runID string) string {
	return fmt.Sprintf("SELECT latest(status) AS status, earliest(started_at) AS startedAt FROM PlaygroundRunHistory WHERE run_id = '%s' %s", runID, playgroundSince)
}

func playgroundCompletionsQuery(runID string) string {
	return fmt.Sprintf("SELECT variation_id, input_id, label_name, model_name, latency_ms, prompt_tokens, completion_tokens, response, blob.id, status, error "+
		"FROM PlaygroundRunCompletionHistory WHERE run_id = '%s' %s LIMIT MAX", runID, playgroundSince)
}

func playgroundEvaluationsQuery(runID string) string {
	return fmt.Sprintf("SELECT variation_id, input_id, metric_name, metric_guid, status, score, passed, threshold, error "+
		"FROM PlaygroundCompletionEvaluation WHERE run_id = '%s' %s LIMIT MAX", runID, playgroundSince)
}

// blobIDs must already be checked against playgroundBlobIDPattern.
func playgroundOverflowQuery(runID string, blobIDs []string) string {
	quoted := make([]string, len(blobIDs))
	for i, id := range blobIDs {
		quoted[i] = "'" + id + "'"
	}

	return fmt.Sprintf("SELECT blob.id, contentEncoding, nr.bundle.index, nr.bundle.count, nr.blob.chunk.count, %s "+
		"FROM PlaygroundRunCompletionHistory WHERE run_id = '%s' AND blob.id IN (%s) %s LIMIT %d",
		blobChunkColumns(), runID, strings.Join(quoted, ", "), playgroundSince, playgroundBlobQueryLimit)
}

// ---------------------------------------------------------------------------
// Row value helpers (NRQL results are untyped maps)
// ---------------------------------------------------------------------------

func rowString(r nrdb.NRDBResult, key string) string {
	s, _ := r[key].(string)

	return s
}

func rowFloat(r nrdb.NRDBResult, key string) *float64 {
	var f float64

	switch v := r[key].(type) {
	case float64:
		f = v
	case float32:
		f = float64(v)
	case int:
		f = float64(v)
	case int32:
		f = float64(v)
	case int64:
		f = float64(v)
	case json.Number:
		parsed, err := v.Float64()
		if err != nil {
			return nil
		}
		f = parsed
	default:
		return nil
	}

	return &f
}

func rowBool(r nrdb.NRDBResult, key string) *bool {
	switch v := r[key].(type) {
	case bool:
		return &v
	case string:
		// some paths return booleans as strings
		switch strings.ToLower(v) {
		case "true":
			t := true
			return &t
		case "false":
			f := false
			return &f
		}
	}

	return nil
}

// ---------------------------------------------------------------------------
// Blob decoding
// ---------------------------------------------------------------------------

// blobChunk returns chunk n (1-based) of a row. NRQL names the column either
// "blob(nr.blob.chunk.N)" or "nr.blob.chunk.N" depending on the path.
func blobChunk(r nrdb.NRDBResult, n int) string {
	if s := rowString(r, fmt.Sprintf("blob(nr.blob.chunk.%d)", n)); s != "" {
		return s
	}

	return rowString(r, fmt.Sprintf("nr.blob.chunk.%d", n))
}

func rowBundleIndex(r nrdb.NRDBResult) float64 {
	if f := rowFloat(r, "nr.bundle.index"); f != nil {
		return *f
	}

	return 0
}

// decodeBlobRows joins the chunks of a stored blob in bundle order, then
// base64-decodes and (when gzip encoded) decompresses them. Rows must all
// belong to the same blob.
func decodeBlobRows(rows []nrdb.NRDBResult) ([]byte, error) {
	sorted := make([]nrdb.NRDBResult, len(rows))
	copy(sorted, rows)
	sort.SliceStable(sorted, func(i, j int) bool { return rowBundleIndex(sorted[i]) < rowBundleIndex(sorted[j]) })

	var payload strings.Builder
	encoding := ""

	for _, r := range sorted {
		if encoding == "" {
			encoding = rowString(r, "contentEncoding")
		}
		// chunks are contiguous from 1
		for i := 1; i <= playgroundMaxBlobChunks; i++ {
			c := blobChunk(r, i)
			if c == "" {
				break
			}
			payload.WriteString(c)
		}
	}

	if payload.Len() == 0 {
		return nil, errors.New("blob has no chunks")
	}

	raw, err := base64.StdEncoding.DecodeString(payload.String())
	if err != nil {
		raw, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(payload.String(), "="))
		if err != nil {
			return nil, fmt.Errorf("blob is not valid base64: %w", err)
		}
	}

	// gzip magic bytes, in case contentEncoding is missing
	if encoding == "gzip" || (encoding == "" && len(raw) > 2 && raw[0] == 0x1f && raw[1] == 0x8b) {
		zr, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("blob is not valid gzip: %w", err)
		}
		defer zr.Close()

		raw, err = io.ReadAll(zr)
		if err != nil {
			return nil, fmt.Errorf("blob could not be decompressed: %w", err)
		}
	}

	return raw, nil
}

// decodeOverflowBlobs turns the rows of the overflow query into
// blob.id -> the response text that did not fit in the event.
// Blobs that cannot be decoded are left out; the caller reports the response as truncated.
func decodeOverflowBlobs(rows []nrdb.NRDBResult) map[string]string {
	byBlob := map[string][]nrdb.NRDBResult{}
	for _, r := range rows {
		if id := rowString(r, "blob.id"); id != "" {
			byBlob[id] = append(byBlob[id], r)
		}
	}

	out := make(map[string]string, len(byBlob))
	for id, group := range byBlob {
		raw, err := decodeBlobRows(group)
		if err != nil || !utf8.Valid(raw) {
			continue
		}
		out[id] = string(raw)
	}

	return out
}

// ---------------------------------------------------------------------------
// Completeness
// ---------------------------------------------------------------------------

type playgroundSnapshot struct {
	runStatus   string
	startedAt   *float64
	completions []nrdb.NRDBResult
	evaluations []nrdb.NRDBResult
	// blob.id -> text after the first 4096 characters. Nil until the run is finished.
	overflow map[string]string
}

type inputSlot struct {
	id      string
	pending bool // a dataset row we have not seen a completion for yet
}

func expectedInputSlots(meta playgroundRunMeta, comps []nrdb.NRDBResult) []inputSlot {
	var slots []inputSlot

	switch {
	case len(meta.inputIDs) > 0:
		for _, id := range meta.inputIDs {
			slots = append(slots, inputSlot{id: id})
		}
	case meta.expectedInputCount > 0:
		// Dataset runs store no inputs. Use the input ids seen so far and pad
		// up to the dataset row count so a half-finished run stays "running".
		seen := map[string]bool{}
		for _, c := range comps {
			if id := rowString(c, "input_id"); id != "" && !seen[id] {
				seen[id] = true
				slots = append(slots, inputSlot{id: id})
			}
		}
		for len(slots) < meta.expectedInputCount {
			slots = append(slots, inputSlot{pending: true})
		}
	default:
		slots = append(slots, inputSlot{})
	}

	return slots
}

// matchEvaluation finds the stored evaluation row for one evaluator on one completion.
// Managed evaluators match by upper-cased name, custom evaluators by metric guid.
// A failed evaluation with no metric name counts for every evaluator of that completion.
func matchEvaluation(evaluatorID string, evals []nrdb.NRDBResult) (nrdb.NRDBResult, bool) {
	for _, e := range evals {
		name := rowString(e, "metric_name")
		guid := rowString(e, "metric_guid")
		if (name != "" && strings.EqualFold(name, evaluatorID)) || (guid != "" && guid == evaluatorID) {
			return e, true
		}
	}
	for _, e := range evals {
		if rowString(e, "status") == playgroundStatusFailed && rowString(e, "metric_name") == "" {
			return e, true
		}
	}

	return nil, false
}

func buildEvaluation(evaluatorID string, row nrdb.NRDBResult, found, timedOut bool) playgroundEvaluation {
	if !found {
		status := playgroundStatusPending
		if timedOut {
			status = playgroundStatusMissing
		}

		return playgroundEvaluation{Evaluator: evaluatorID, ID: evaluatorID, Status: status}
	}

	ev := playgroundEvaluation{Evaluator: evaluatorID, ID: evaluatorID}
	if name := rowString(row, "metric_name"); name != "" {
		ev.Evaluator = name
	}
	if guid := rowString(row, "metric_guid"); guid != "" {
		ev.ID = guid
	}

	if rowString(row, "status") == playgroundStatusSuccess {
		ev.Status = playgroundStatusSuccess
		ev.Score = rowFloat(row, "score")
		ev.Passed = rowBool(row, "passed")
		ev.Threshold = rowFloat(row, "threshold")
	} else {
		ev.Status = playgroundStatusFailed
		ev.Error = rowString(row, "error")
	}

	return ev
}

func resolvedStatus(status string) bool {
	return status == playgroundStatusSuccess || status == playgroundStatusFailed
}

// assessPlaygroundRun builds the result list and decides the run state.
//
// A run is complete when its status is SUCCESS or FAILED, every
// variation x input pair has a completion, and every successful completion
// has a stored evaluation for each evaluator. The run status alone never
// means done: SUCCESS only says the run was queued.
func assessPlaygroundRun(meta playgroundRunMeta, snap playgroundSnapshot, timedOut bool) playgroundResults {
	slots := expectedInputSlots(meta, snap.completions)
	results := make([]playgroundResult, 0, len(meta.variants)*len(slots))
	allDone := true

	for _, v := range meta.variants {
		dropped := droppedCompletion(snap, v.id)

		for _, slot := range slots {
			entry, done := assessPlaygroundSlot(meta, snap, v, slot, dropped, timedOut)
			if !done {
				allDone = false
			}

			results = append(results, entry)
		}
	}

	out := playgroundResults{RunID: meta.runID, RunStatus: snap.runStatus, Results: results}
	if out.RunStatus == "" {
		out.RunStatus = "PENDING"
	}

	if snap.startedAt != nil {
		out.StartedAt = time.UnixMilli(int64(*snap.startedAt)).UTC().Format(time.RFC3339)
	}

	out.State = playgroundRunState(snap.runStatus, allDone, timedOut)

	return out
}

// droppedCompletion is the failed completion of a variation that was dropped before running: it has no input id.
func droppedCompletion(snap playgroundSnapshot, variationID string) nrdb.NRDBResult {
	for _, c := range snap.completions {
		if rowString(c, "variation_id") == variationID && rowString(c, "input_id") == "" && rowString(c, "status") == playgroundStatusFailed {
			return c
		}
	}

	return nil
}

// assessPlaygroundSlot builds the entry of one variation x input pair. done is false while the completion or
// one of its evaluations has not resolved.
func assessPlaygroundSlot(meta playgroundRunMeta, snap playgroundSnapshot, v playgroundVariantMeta, slot inputSlot, dropped nrdb.NRDBResult, timedOut bool) (playgroundResult, bool) {
	entry := playgroundResult{VariationID: v.id, Label: v.label, Model: v.model, InputID: slot.id}

	row := dropped
	if row == nil && !slot.pending {
		for _, c := range snap.completions {
			if rowString(c, "variation_id") == v.id && rowString(c, "input_id") == slot.id {
				row = c

				break
			}
		}
	}

	if row == nil {
		entry.Status = playgroundStatusPending
		if timedOut {
			entry.Status = playgroundStatusMissing
		}

		return entry, false
	}

	if rowString(row, "status") != playgroundStatusSuccess {
		entry.Status = playgroundStatusFailed
		entry.Error = rowString(row, "error")

		return entry, true
	}

	entry.Status = playgroundStatusSuccess
	fillCompletion(&entry, row, snap.overflow)

	var mine []nrdb.NRDBResult

	for _, e := range snap.evaluations {
		if rowString(e, "variation_id") == v.id && rowString(e, "input_id") == slot.id {
			mine = append(mine, e)
		}
	}

	done := true

	for _, evaluatorID := range meta.evaluators {
		hit, found := matchEvaluation(evaluatorID, mine)

		ev := buildEvaluation(evaluatorID, hit, found, timedOut)
		if !resolvedStatus(ev.Status) {
			done = false
		}

		entry.Evaluations = append(entry.Evaluations, ev)
	}

	return entry, done
}

// playgroundRunState decides the state of the run from its status and whether everything has resolved.
func playgroundRunState(runStatus string, allDone, timedOut bool) string {
	runFinished := runStatus == "SUCCESS" || runStatus == "FAILED"

	switch {
	case runStatus == "FAILED":
		return playgroundStateFailed
	case allDone && runFinished:
		return playgroundStateComplete
	case timedOut:
		return playgroundStateTimedOut
	default:
		return playgroundStateRunning
	}
}

func fillCompletion(entry *playgroundResult, row nrdb.NRDBResult, overflow map[string]string) {
	response := rowString(row, "response")
	blobID := rowString(row, "blob.id")

	switch {
	case blobID != "":
		if rest, ok := overflow[blobID]; ok {
			response += rest
		} else {
			// Not fetched yet, or the blob could not be read: say so.
			entry.ResponseTruncated = true
		}
	case len(utf16.Encode([]rune(response))) > playgroundResponseInlineMax:
		// The service puts a value into a blob only when it is longer than the inline maximum, in UTF-16 units,
		// so a longer text with no blob cannot be complete. Exactly the maximum is stored whole.
		entry.ResponseTruncated = true
	}

	entry.Response = &response
	entry.LatencyMs = rowFloat(row, "latency_ms")
	entry.PromptTokens = rowFloat(row, "prompt_tokens")
	entry.CompletionTokens = rowFloat(row, "completion_tokens")
}

// ---------------------------------------------------------------------------
// Fetching and polling
// ---------------------------------------------------------------------------

// errPlaygroundRunNotFound is returned when no stored config exists for the run id.
var errPlaygroundRunNotFound = errors.New("run not found: no stored config for this run id (wrong run id, wrong account, or older than 30 days)")

func loadPlaygroundRunMeta(ctx context.Context, nrql playgroundNRQLFunc, runID string) (playgroundRunMeta, error) {
	rows, err := nrql(ctx, playgroundConfigQuery(runID))
	if err != nil {
		return playgroundRunMeta{}, fmt.Errorf("failed to read the stored run config: %w", err)
	}

	var withBlob []nrdb.NRDBResult
	for _, r := range rows {
		if rowString(r, "blob.id") != "" {
			withBlob = append(withBlob, r)
		}
	}
	if len(withBlob) == 0 {
		return playgroundRunMeta{}, errPlaygroundRunNotFound
	}

	raw, err := decodeBlobRows(withBlob)
	if err != nil {
		return playgroundRunMeta{}, fmt.Errorf("failed to decode the stored run config: %w", err)
	}

	var cfg playgroundStoredConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return playgroundRunMeta{}, fmt.Errorf("stored run config is not valid JSON: %w", err)
	}
	if len(cfg.Variations) == 0 {
		return playgroundRunMeta{}, errors.New("stored run config has no variations")
	}

	return metaFromStoredConfig(runID, cfg), nil
}

func fetchPlaygroundSnapshot(ctx context.Context, nrql playgroundNRQLFunc, runID string) (playgroundSnapshot, error) {
	var snap playgroundSnapshot

	status, err := nrql(ctx, playgroundStatusQuery(runID))
	if err != nil {
		return snap, fmt.Errorf("failed to read the run status: %w", err)
	}
	if len(status) > 0 {
		snap.runStatus = rowString(status[0], "status")
		snap.startedAt = rowFloat(status[0], "startedAt")
	}

	// Like the UI: wait for the run status first, then read completions and evaluations.
	if snap.runStatus != "SUCCESS" && snap.runStatus != "FAILED" {
		return snap, nil
	}

	if snap.completions, err = nrql(ctx, playgroundCompletionsQuery(runID)); err != nil {
		return snap, fmt.Errorf("failed to read the completions: %w", err)
	}
	if snap.evaluations, err = nrql(ctx, playgroundEvaluationsQuery(runID)); err != nil {
		return snap, fmt.Errorf("failed to read the evaluations: %w", err)
	}

	return snap, nil
}

type playgroundPollOptions struct {
	wait    bool
	timeout time.Duration

	// Injected so tests do not sleep.
	sleep func(ctx context.Context, d time.Duration) error
	now   func() time.Time

	// progress goes to stderr; stdout is reserved for the JSON result.
	progress io.Writer
}

func sleepContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (o *playgroundPollOptions) progressf(format string, a ...interface{}) {
	if o.progress != nil {
		fmt.Fprintf(o.progress, format+"\n", a...)
	}
}

func progressCounts(res playgroundResults) (done, total, evalDone, evalTotal int) {
	for _, r := range res.Results {
		total++
		if resolvedStatus(r.Status) {
			done++
		}
		for _, e := range r.Evaluations {
			evalTotal++
			if resolvedStatus(e.Status) {
				evalDone++
			}
		}
	}

	return
}

// getPlaygroundResults reads the results of a run once, or with opts.wait polls
// until the run is finished, failed or the timeout passes. After a timeout the
// partial results are still returned, with state "timed_out".
func getPlaygroundResults(ctx context.Context, nrql playgroundNRQLFunc, meta playgroundRunMeta, opts playgroundPollOptions) (playgroundResults, error) {
	if opts.sleep == nil {
		opts.sleep = sleepContext
	}
	if opts.now == nil {
		opts.now = time.Now
	}

	start := opts.now()
	var last playgroundResults
	var lastSnap playgroundSnapshot
	errCount := 0

	for attempt := 0; ; attempt++ {
		snap, err := fetchPlaygroundSnapshot(ctx, nrql, meta.runID)
		if err != nil {
			errCount++
			// A single read is not retried. While waiting, a few transient
			// failures are tolerated, but never past the timeout.
			if ctx.Err() != nil {
				return last, ctx.Err()
			}
			if !opts.wait || errCount >= playgroundMaxPollErrors || opts.now().Sub(start) >= opts.timeout {
				return last, err
			}
			opts.progressf("warning: %v (retrying)", err)
			if err := opts.sleep(ctx, playgroundDelay(attempt)); err != nil {
				return last, err
			}

			continue
		}

		errCount = 0
		lastSnap = snap

		timedOut := opts.wait && opts.now().Sub(start) >= opts.timeout
		last = assessPlaygroundRun(meta, lastSnap, timedOut)

		if last.State != playgroundStateRunning || !opts.wait {
			break
		}

		done, total, evalDone, evalTotal := progressCounts(last)
		delay := playgroundDelay(attempt)
		if remaining := opts.timeout - opts.now().Sub(start); remaining < delay {
			delay = remaining
		}
		if delay < 0 {
			delay = 0
		}
		opts.progressf("run %s: status %s, completions %d/%d, evaluations %d/%d, next check in %s",
			meta.runID, last.RunStatus, done, total, evalDone, evalTotal, delay.Round(100*time.Millisecond))

		if err := opts.sleep(ctx, delay); err != nil {
			return last, err
		}
	}

	// The run has settled (or timed out). Only now fetch the long-response blobs.
	last = withOverflow(ctx, nrql, meta, lastSnap, last.State == playgroundStateTimedOut, opts)

	return last, nil
}

func withOverflow(ctx context.Context, nrql playgroundNRQLFunc, meta playgroundRunMeta, snap playgroundSnapshot, timedOut bool, opts playgroundPollOptions) playgroundResults {
	seen := map[string]bool{}
	var ids []string
	for _, c := range snap.completions {
		id := rowString(c, "blob.id")
		if id != "" && !seen[id] && playgroundBlobIDPattern.MatchString(id) {
			seen[id] = true
			ids = append(ids, id)
		}
	}

	if len(ids) > 0 {
		snap.overflow = map[string]string{}
		for start := 0; start < len(ids); start += playgroundBlobBatchSize {
			end := start + playgroundBlobBatchSize
			if end > len(ids) {
				end = len(ids)
			}

			rows, err := nrql(ctx, playgroundOverflowQuery(meta.runID, ids[start:end]))
			if err != nil {
				// Keep the 4096 characters we have; responseTruncated is set for them.
				opts.progressf("warning: could not read long responses: %v", err)

				continue
			}
			for id, text := range decodeOverflowBlobs(rows) {
				snap.overflow[id] = text
			}
		}
	}

	return assessPlaygroundRun(meta, snap, timedOut)
}

// hasPlaygroundResults reports whether a read got far enough to have anything to show.
func hasPlaygroundResults(res playgroundResults) bool {
	return res.RunID != "" && len(res.Results) > 0
}

// playgroundExitCode maps a run state to the process exit code:
// 0 finished, 1 failed, 2 timed out.
func playgroundExitCode(state string) int {
	switch state {
	case playgroundStateFailed:
		return 1
	case playgroundStateTimedOut:
		return 2
	default:
		return 0
	}
}

func parsePlaygroundTimeout(s string) (time.Duration, error) {
	if s == "" {
		return playgroundDefaultTimeout, nil
	}

	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("invalid --timeout %q: use a duration such as 90s or 3m", s)
	}
	if d <= 0 {
		return 0, fmt.Errorf("invalid --timeout %q: must be greater than zero", s)
	}

	return d, nil
}
