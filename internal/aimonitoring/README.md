# AI Monitoring CLI - Command Reference

A command-line interface for querying New Relic AI Monitoring telemetry — the NRDB events reported by APM agents instrumenting LLM libraries (OpenAI, Bedrock, LangChain, etc.) and the applications that report them.

## Prerequisites

```bash
export NEW_RELIC_API_KEY="NRAK-YOUR-API-KEY-HERE"
export NEW_RELIC_ACCOUNT_ID="your-account-id"
```

## Commands

- **`newrelic aimonitoring events`** — look up your AI Monitoring data, like token usage, errors, or the actual prompts/responses sent to the LLM
  - `--type` — what kind of data you want: `summary` (default, token counts/cost), `message` (prompt/response text), or `embedding`, `feedback`, `tool`, `agent`, `vectorsearch`, `vectorsearchresult`
  - `--select`, `--where`, `--since`, `--limit` — pick which fields to show, filter the results, and set the time range
- **`newrelic aimonitoring application search`** — find out which of your applications are using AI/LLMs
  - `--tags` — only show apps with a matching tag (e.g. `aiEnabledApp:true`)
  - `--name` — look up one specific app by name
  - `--since` — how far back to look (default `7 days ago`)
- **`newrelic aimonitoring dataset search`** — list the AI Monitoring datasets you have access to
  - `--name` — only show datasets whose name contains this value (case-insensitive)
- **`newrelic aimonitoring dataset create-csv`** — create a dataset in the current account from a CSV file
  - `--name`, `--mode` (`TEXT` or `SINGLE_TURN`), `--file`, `--input-cols` — the dataset name, record mode, CSV file and the columns that make up each record's input (exactly one for `TEXT`; all required)
  - `--expected-col`, `--context-col` — the columns holding each record's expected output and context
  - `--description` — a description of the dataset's purpose
- **`newrelic aimonitoring dataset create-json`** — create a dataset in the current account from a JSON file of records
  - `--name`, `--mode` (`TEXT`, `SINGLE_TURN` or `MULTI_TURN`), `--file` — the dataset name, record mode and records file (all required)
  - `--description` — a description of the dataset's purpose
- **`newrelic aimonitoring dataset delete`** — permanently delete a dataset and all of its versions
  - `--id` — the dataset to delete (required)
  - `--yes` — skip the confirmation prompt
- **`newrelic aimonitoring dataset delete-version`** — permanently delete one version of a dataset
  - `--id`, `--version-id` — the dataset and the version to delete (both required)
  - `--yes` — skip the confirmation prompt
- **`newrelic aimonitoring dataset records`** — get the records of a dataset version
  - `--id`, `--version-id` — the dataset and the version to read (both required)
  - `--record-ids` — only return these record IDs, comma-separated
  - `--limit` — the maximum number of records to return (default `0`, every record)
- **`newrelic aimonitoring dataset-version list`** — list every version of a dataset
  - `--dataset-id` — the dataset to list versions for (required, get it from `dataset search`)
- **`newrelic aimonitoring playground results`** — read the results of a playground run, optionally waiting for it to finish
  - `--run-id` — the run to read (required)
  - `--wait` — poll until the run has finished; `--timeout` — how long to wait (default `3m`)
- **`newrelic aimonitoring playground history`** — list your past playground runs, newest first
  - `--since` (default `30 days ago`), `--limit` (default `30`, up to `100`)
  - `--model <id,...>`, `--evaluator <name,...>` — only runs that use one of these models or evaluators
- **`newrelic aimonitoring playground config`** — get the config a past run used, in the shape of the playground run input
  - `--run-id` — the run to read (required)
  - `--output-file` — write the config to this JSON file instead of printing it
- **`newrelic aimonitoring playground evaluators`** — list the evaluators a playground run can use (managed and custom)
- **`newrelic aimonitoring model-provider list`** — list the model providers set up for AI Monitoring evaluations in the current account

## Command Reference

### `aimonitoring application search` - Find applications reporting AI Monitoring telemetry

Searches for entities that reported AI Monitoring events within a time window and resolves them to New Relic entities. Start broad with `--tags` to see all AI-related entities, then narrow further to a single application with `--name`. Output is trimmed to just the application `name` and `entityGuid` for each match.

**Flags:** `--since` (default `7 days ago`), `--tags` (optional, format `tagKey1:tagValue1,tagKey2:tagValue2` — entities must match every tag given), `--name` (optional, narrows to a single application name).

```bash
# see all AI-related entities reporting telemetry in the window
newrelic aimonitoring application search --since "7 days ago" --tags aiEnabledApp:true
```

**Response:**

```json
[
  {
    "name": "checkout-service",
    "entityGuid": "MTIzfEFQTXxBUFBMSUNBVElPTnwxMjM"
  }
]
```

```bash
# narrow further to a specific application by name
newrelic aimonitoring application search --tags aiEnabledApp:true --name checkout-service
```

> `--tags` filters the entities _resolved from_ the AI Monitoring NRDB query (tags live on the entity, not on the LLM events themselves). `--name` is applied as part of the underlying NRQL query, since `appName` is reported directly on the LLM events.

### `aimonitoring dataset search` - Find AI Monitoring datasets

Lists every `AIM_DATASET` entity the user has access to, following `nextCursor` so every page is returned. The entity search API only filters by type, so `--name` is applied client-side as a case-insensitive partial match: any dataset whose name contains the given value is returned.

**Flags:** `--name` (optional, omit to list every dataset).

```bash
newrelic aimonitoring dataset search --name "My Dataset"
```

**Response:**

```json
[
  {
    "id": "MTIzfEFJTXxEQVRBU0VUfDE",
    "name": "My Dataset",
    "description": "Customer support prompts",
    "variables": ["input"],
    "latestVersion": 2,
    "latestVersionId": "MTIzfEFJTXxEQVRBU0VUX1ZFUlNJT058Mg",
    "mode": "SINGLE_TURN",
    "tags": [{ "key": "env", "values": ["prod"] }]
  }
]
```

### `aimonitoring dataset create-csv` - Create a dataset from a CSV file

Creates a dataset scoped to the current account (`NEW_RELIC_ACCOUNT_ID` / `--accountId`). `--file` must have a header row; each following row becomes one record. Every column named by the `--input-cols`, `--expected-col` and `--context-col` arguments must appear in the header.

**Flags:** `--name`, `--mode`, `--file`, `--input-cols` (required), `--expected-col`, `--context-col`, `--description` (optional).

`--mode TEXT` takes exactly one input column; `--mode SINGLE_TURN` takes one or more, comma-separated. Column names must match the header exactly, so quote names that contain spaces. For example, given this `support.csv`:

```csv
user question,product,answer,docs
How do I find slow transactions?,APM,Open the Transactions page and sort by time,https://docs.newrelic.com/docs/apm
How do I search logs?,Logs,Use the Logs UI query bar,https://docs.newrelic.com/docs/logs
```

import it with two input columns:

```bash
newrelic aimonitoring dataset create-csv --name "Support Questions" --mode SINGLE_TURN --file support.csv \
  --input-cols "user question,product" --expected-col answer --context-col docs
```

**Response:**

```json
{
  "datasetId": "MTIzfEFJTXxEQVRBU0VUfDE",
  "versionId": "MTIzfEFJTXxEQVRBU0VUX1ZFUlNJT058MQ"
}
```

### `aimonitoring dataset create-json` - Create a dataset from a JSON file

Creates a dataset scoped to the current account (`NEW_RELIC_ACCOUNT_ID` / `--accountId`). `--file` must contain a JSON array of records; each record needs an `input` and may have `expected`, `context` and `additionalFields` (an object). For `TEXT`, `input` is a string; for `SINGLE_TURN` and `MULTI_TURN` it is an array of turns, each an object of template variables. Unknown fields are rejected so typos fail before anything is sent.

**Flags:** `--name`, `--mode`, `--file` (required), `--description` (optional).

```json
[{ "input": "What is New Relic?", "expected": "An observability platform" }]
```

```bash
newrelic aimonitoring dataset create-json --name "My Dataset" --mode TEXT --file records.json
```

**Response:**

```json
{
  "datasetId": "MTIzfEFJTXxEQVRBU0VUfDE",
  "versionId": "MTIzfEFJTXxEQVRBU0VUX1ZFUlNJT058MQ"
}
```

### `aimonitoring dataset-version list` - List the versions of a dataset

Lists every version of the given dataset, ordered by version number.

**Flags:** `--dataset-id` (required).

```bash
newrelic aimonitoring dataset-version list --dataset-id "MTIzfEFJTXxVRBU0VUfDE"
```

**Response:**

```json
[
  {
    "id": "MTIzfEFJTXxEQVRBU0VUX1NJT058MQ",
    "name": "My Dataset v1",
    "aimDataset": "MTIzfEFJTXxEQVRBU0VUfDE",
    "version": 1,
    "message": "initial import",
    "recordCount": 69,
    "variables": ["input"],
    "metadata": { "createdAt": 1793815928536, "updatedAt": 1793815928713 }
  }
]
```

### `aimonitoring dataset records` - Get the records of a dataset version

Returns the records of the given dataset version, following `nextCursor` so every page is returned. The records API has no limit argument, so `--limit` is applied client-side: paging stops once enough records have been fetched.

**Flags:** `--id`, `--version-id` (required, get the version ID from `dataset-version list`), `--record-ids`, `--limit` (optional).

```bash
newrelic aimonitoring dataset records --id <datasetId> --version-id <versionId>
newrelic aimonitoring dataset records --id <datasetId> --version-id <versionId> --record-ids 1,2,3
newrelic aimonitoring dataset records --id <datasetId> --version-id <versionId> --limit 10
```

**Response:**

```json
[
  {
    "id": 1,
    "input": { "question": "What is New Relic?" },
    "expected": "An observability platform.",
    "context": "product FAQ",
    "additionalFields": { "source": "csv" }
  }
]
```

### `aimonitoring dataset delete` / `delete-version` - Delete datasets and dataset versions

`delete` permanently deletes a dataset together with every one of its versions. `delete-version` permanently deletes a single version; **if it is the only version left, the dataset itself is deleted too**. Neither can be undone.

Both commands ask for confirmation first, defaulting to No. When no terminal is available (scripts, CI, AI assistants) the prompt cannot be answered, so the command exits with an error and nothing is deleted — pass `--yes` to delete without prompting.

```bash
newrelic aimonitoring dataset delete --id <datasetId>
newrelic aimonitoring dataset delete-version --id <datasetId> --version-id <versionId>

# non-interactive
newrelic aimonitoring dataset delete --id <datasetId> --yes
```

**Response:**

```json
{ "datasetId": "MTIzfEFJTXxEQVRBU0VUfDE" }
```

```json
{ "versionId": "MTIzfEFJTXxEQVRBU0VUX1ZFUlNJT058Mg" }
```

### `aimonitoring playground results` - Read the results of a playground run

Prints one entry per completion (one variation run against one input): the response, latency, token counts and, for every evaluator, its score, whether it passed and the threshold.

**Flags:** `--run-id` (required), `--wait`, `--timeout` (default `3m`, only used with `--wait`), `--llm-response`, `--evaluator-response`.

```bash
# what is stored right now
newrelic aimonitoring playground results --run-id <runId>

# wait for the run to finish (progress goes to stderr, JSON to stdout)
newrelic aimonitoring playground results --run-id <runId> --wait --timeout 5m > results.json

# only what the model produced (response, latency, tokens)
newrelic aimonitoring playground results --run-id <runId> --llm-response

# only what the evaluators said (score, pass/fail, threshold)
newrelic aimonitoring playground results --run-id <runId> --evaluator-response
```

Each entry keeps its variation, input and status with either flag. Without a flag, or with both, everything is printed.

With `--wait` the command checks after 2s and backs off to every 10s until the run status is `SUCCESS` or `FAILED`, every variation × input has a completion, and every evaluator has a result for every successful completion. A `SUCCESS` status alone does not mean the run is done: it only means the run was queued.

Responses longer than 4096 characters are stored as the first 4096 characters plus a blob. The command reads the blob (through the `blob()` NRQL function) and returns the full response. If the blob cannot be read, the entry has `"responseTruncated": true`.

**Exit codes:** `0` finished (without `--wait`: the stored results were printed), `1` the run failed or could not be read, `2` the timeout passed before the run finished (the partial results are still printed).

**Response:**

```json
{
  "runId": "1ddb46c2-aa1a-4de1-904a-78fb1111987e",
  "state": "complete",
  "runStatus": "SUCCESS",
  "startedAt": "2026-11-30T08:44:38Z",
  "results": [
    {
      "variationId": "variant_1",
      "label": "Variant A",
      "model": "gpt-4o",
      "inputId": "varset_1",
      "status": "success",
      "response": "...",
      "latencyMs": 18399,
      "promptTokens": 27,
      "completionTokens": 1322,
      "evaluations": [
        { "evaluator": "TOXICITY", "id": "<evaluatorId>", "status": "success", "score": 0.085, "passed": true, "threshold": 0.5 }
      ]
    }
  ]
}
```

`state` is `running`, `complete`, `failed` or `timed_out`. A completion or evaluation has the status `success`, `failed` (with an `error`), `pending` (not stored yet) or `missing` (still absent when the timeout passed). Runs are looked up in the last 30 days.

### `aimonitoring playground history` - List your past playground runs

Lists the runs you started, newest first, like the run history table in the playground. For every run: the run id, when it started, its latest status, the variants (label and model), the evaluators, and the **names** of the input variables (never their values).

**Flags:** `--since` (default `30 days ago`; also `7d`, `12h`, `2w` or a date like `2026-11-01`), `--limit` (default `30`, 1 to 100), `--model <id,...>`, `--evaluator <name,...>` (comma separated, any case).

```bash
newrelic aimonitoring playground history
newrelic aimonitoring playground history --since 7d --limit 10
newrelic aimonitoring playground history --model gpt-4o,gpt-4.1 --evaluator toxicity
```

- **Your runs:** the runs started by the current user in the active account (`triggered_by`).
- **Filters come before the limit:** with `--model` or `--evaluator`, older runs are read until `--limit` matching runs are found, or until 200 runs have been checked (a note on stderr says so).
- **Evaluators** are the ones that produced a result for the run (`uniques(metric_name)` on `PlaygroundCompletionEvaluation`, as in the UI). Managed evaluators are shown by their label (`Answer relevancy`) and can be filtered by the label or the stored name (`ANSWER_RELEVANCY`). Custom evaluators keep their name.
- **Variants and variable names** come from the config stored with each run. If it cannot be read, the run is still listed with empty `variants` and `variables`, and a warning goes to stderr.
- **How far back:** only as far as the account keeps its events (30 days on the staging account used for testing).

**Response:**

```json
[
  {
    "runId": "657a12de-2b05-4751-98b0-18f6f357addb",
    "startedAt": "2026-12-01T12:02:41Z",
    "status": "SUCCESS",
    "variants": [
      { "label": "Variant A", "model": "gpt-4o" },
      { "label": "Variant B", "model": "gpt-4.1" }
    ],
    "evaluators": ["Jailbreak", "Answer relevancy", "MY CUSTOM EVALUATOR"],
    "variables": ["topic", "tone"]
  }
]
```

`status` is the latest status of the run (`PENDING`, `SUCCESS`, `FAILED`), or `UNKNOWN` if it could not be read.

### `aimonitoring playground config` - Get the config a past run used

Prints the configuration that was stored with a run, in the shape of the playground run input (`variations`, `inputs`, `evaluators` and `dataset`, without the playground entity), so that it can be edited and run again. The stored model parameters (`params`) are printed as `modelParams`.

**Flags:** `--run-id` (required), `--output-file` (optional).

```bash
newrelic aimonitoring playground config --run-id <runId>

# save it to edit it
newrelic aimonitoring playground config --run-id <runId> --output-file config.json
```

- **Output file:** written as JSON, readable by you only (`0600`). An existing file is never replaced; the command stops with an error instead. Nothing is printed to stdout when `--output-file` is used.
- **Sensitive data:** the config holds the prompts and the input values exactly as they were stored. A warning on stderr reminds you to check it before you share it.
- **Dataset runs:** `dataset` holds the dataset id, the dataset version id (not `latest`) and the ids of the rows. `inputs` is empty.
- **How far back:** the run is looked up 365 days back, as far as the account keeps its events. The config is then read from a window of one day around the time the run started.
- Warnings go to stderr and the JSON to stdout.

**Response:**

```json
{
  "variations": [
    {
      "variationId": "variant_1",
      "labelName": "Variant A",
      "providerId": "<providerId>",
      "modelId": "gpt-4o",
      "modelParams": [{ "key": "temperature", "value": "1.0" }],
      "messages": [
        { "role": "SYSTEM", "content": "You are a helpful assistant." },
        { "role": "USER", "content": "Explain {{topic}}." }
      ]
    }
  ],
  "inputs": [
    { "inputId": "varset_1", "values": [{ "name": "topic", "value": "cats" }] }
  ],
  "evaluators": ["TOXICITY"]
}
```

### `aimonitoring playground evaluators` - List the evaluators a run can use

Lists the evaluators of the active account: the built-in (**managed**) ones and the ones created in the account (**custom**). For each: `id`, `name` and `type`, and for managed evaluators a `status`. Use the `id` in the `evaluators` list of a playground run. It has no flags.

```bash
newrelic aimonitoring playground evaluators
```

- **Managed:** read from the account's `AI_EVALUATION_CONFIG` entity. The id is the evaluator type (`TOXICITY`) and the name is its label (`Toxicity`). Every evaluation of that config is listed, whatever its `enabled` flag says, as in the playground page (the service runs a requested one without checking the flag). `TOPIC_CONTROL` is never listed: the service drops it from a run and the page hides it.
- **Custom:** the `CUSTOM_EVALUATION` entities that belong to the account. The id is the entity id and the name is the one given to the evaluator.
- **Status (managed only):** `available`, or `coming soon` for `FAITHFULNESS` and `CONTEXTUAL_RELEVANCY`. The account config enables them, but the playground UI greys them out because their results are not wired up yet. They are still listed. The list is a copy of the UI's (`DISABLED_MANAGED_EVALUATOR_TYPES`), so it has to follow the UI.
- **Status of a custom evaluator:** `deprecated` when the model it judges with is no longer in the account's model list, as the UI greys it out; an evaluator whose setup is not finished is left out. This needs the evaluator's model fields and the model list, which a user API key cannot read yet, so until then no custom evaluator is marked or left out. Deprecated ones are not offered by `run` and a run file that names one is refused.
- **Order:** managed evaluators first, then custom ones, each sorted by name.
- **Drafts:** a custom evaluator that is still being set up cannot be told apart from a finished one with an API key (`lastCompletedStep` is hidden), so it is listed too, and it has no `status`.
- **Score polarity** (whether a high score is good or bad) is not shown. It is hidden for custom evaluators, and the playground uses it only to colour and rank scores.

**Response:**

```json
[
  { "id": "ANSWER_RELEVANCY", "name": "Answer relevancy", "type": "managed", "status": "available" },
  { "id": "FAITHFULNESS", "name": "Faithfulness", "type": "managed", "status": "coming soon" },
  { "id": "<entityId>", "name": "My judge", "type": "custom" }
]
```

### `aimonitoring model-provider list` - List AI Monitoring model providers

Lists every `AI_PROVIDER_CONFIG` entity in the current account (`NEW_RELIC_ACCOUNT_ID` / `--accountId`), following `nextCursor` so every page is returned.

```bash
newrelic aimonitoring model-provider list --accountId 123
```

**Response:**

```json
[
  {
    "id": "MTIzfE5HRVB8QUlfUFJPVklERVJfQ09ORklHfDE",
    "name": "OpenAI judge",
    "description": "Judge model for support evals",
    "enabled": true
  }
]
```

### `aimonitoring playground run` - Start a playground run

> **Needs access that customer API keys do not have yet.** Starting a run and creating the playground entity are not confirmed to work with a User API key. The run and the search for your playground go through newrelic-client-go. Creating the playground (only needed when your account has none) is not in the schema a User API key sees, so when it is refused the command says to open the AI Monitoring playground in the New Relic UI once, which creates it, and to run again. The command is written but not yet tested against a live account with a real run; `--dry-run` works today.

Without `--file` the command asks for everything in the terminal, one question at a time, and prints the run id when the run has started:

1. **Variant name.** The default is `Variant A`, then `Variant B`. The same rules as the playground UI apply: required, up to 100 characters, none of `@ # $ % / \ ? , "`, no duplicates.
2. **Model provider**, from the providers saved in the account, then the **model** of that provider. If the API key cannot read the provider type or the model list yet, the models you used with that provider in your recent runs are offered, and you can always type a model id.
3. **Model settings**, like the UI's parameter fields. Models have different settings, so each one is read from the selected model: for every setting you see its name, description, **default** and the **range** it accepts, and choose to keep the default or edit it. A typed value is checked against the setting's own range, allowed values or type. "Use all the defaults" skips the questions. If the API key cannot read the model's settings yet, the values known from your earlier runs with that model are shown and can be kept or edited, but their ranges cannot be checked. When none are known, no settings are made up and the provider's own defaults apply, unless you add settings by name.
4. **System prompt** (optional) and **user prompt**, typed on one line and finished with Enter. To put a value into a prompt, write it as `{{name}}`, with two curly brackets on each side (for example `{{customer_message}}`); with a dataset, the name is one of its columns. A single pair, `{name}`, is plain text and is not filled in, and the questions say so when they see one. For a long or multi-line prompt type `@editor` to write it in your editor, or `@file:PATH` to read it from a file (typing just `@file` asks for the path).
5. **Another variant?** Each later variant asks for its own name, may reuse the model and prompts of the previous one, and goes through the model settings again. A run has up to 5 variants.
6. **Dataset?** If yes, the datasets of the account are listed (a multi-turn dataset cannot be used in a run, so it is not offered), then the versions (newest first, the latest marked, with the record count), then the records (up to 5, shown with their expected answer). This is the same choice as the dataset picker in the playground.
7. With a dataset, each `{{name}}` in your prompts is checked against the dataset's columns. If none matches, you can edit the prompt, choose another dataset, use the dataset anyway, or continue without a dataset. A name the dataset lacks gets these choices: use one of the columns instead (the prompt is rewritten), type one value used for every chosen row (the rows are then sent as inputs and the dataset is not referenced, as the playground page does), leave it as plain text, edit the prompt, choose another dataset, or continue without a dataset. Without a dataset, you are asked for a value of each placeholder, and **Add another input** adds more sets of values (up to 5 inputs; the prompts run once for each).
8. **Evaluators?** If yes, choose the type: managed, custom or both. Only the chosen types are listed, and you pick any number of them. The ones the UI greys out as "coming soon", and custom ones that are deprecated, are not offered.
9. **Your run.** The summary and the whole config are shown, and you choose: **Run it**, **Save it to a file** (`playground-run.json` by default, readable only by you, and never overwriting a file), **Edit it** (opens your editor; an edit that is not valid is not used) or **Cancel**. Saving and editing come back to the same question. Nothing starts until you choose **Run it**.

Then read the answers with `playground results --run-id <runId>`.

**From a JSON file.** Save a template, edit it, check it and start it:

```bash
newrelic aimonitoring playground run --json                      # saves playground-run.json
# edit playground-run.json
newrelic aimonitoring playground run --file playground-run.json --dry-run   # checks it, starts nothing
newrelic aimonitoring playground run --file playground-run.json             # starts the run
```

The file names things the way a person does: a saved provider by its name, evaluators by name (or id), `params` as numbers, and the `{{placeholders}}` values under `inputs`. Before anything starts, **every problem is listed together with its place** and, for a name that is almost right, a "did you mean":

```
Error: the run config has 2 problems (playground-run.json):
  variants[0].model.provider: provider "my-openai" not found. You have 93 providers, the closest are: "OpenAI", "OpenAi", ... Did you mean "OpenAI"?
  evaluators[1]: evaluator "my-custom-evaluator" not found. List them with: newrelic aimonitoring playground evaluators
```

**A dataset** goes in its own file. `run --dataset-json` saves `playground-dataset.json` (an example to fill in: the dataset's entity id, the id of the version and the row positions: 1 to 5 of them), and the `datasetFile` entry of the run file names it (a relative path is read from the folder of the run file). The dataset can also be written in the run file as a `dataset` entry. A dataset gives the values of the `{{placeholders}}`, so `inputs` must be left out: when a run has both, the service uses only the inputs and ignores the dataset's rows, so the CLI refuses it. A dataset row fills the `{{variable}}` named like a column of the dataset (`{{input}}` for a text dataset); if no prompt uses one, the rows change nothing and every row runs the same prompt. The questions warn about that, and offer to go on without the dataset, as the playground page does. A problem in the dataset (an example text left in, a missing id or version, no rows, more than 5 rows, a row that is not a whole number from 0, a repeated row, a file that cannot be read) is listed with the file name, together with the problems of the run file. The dataset's entity id is not checked against the account, and neither is whether a row position exists in the version (the service rejects a position past the last row).

**Rows are positions, not record ids.** The service reads each entry of `rows` as the 0-based position of the row in the version (`0` is the first row), as the playground UI's dataset picker numbers them. The records returned by `dataset records` have their own ids, which can differ from their positions. The interactive run lists rows by position (`#0`, `#1`, ...), and the same number is the `inputId` of that row in `results`.

`--json` and `--dataset-json` never overwrite a file; use `--output-file` for another name. The files can hold prompts, so only the owner can read them.

Instead of the JSON file above, `--file` also takes a YAML file, or the run input printed by `playground config`.

**Flags:** `--file` (`-` for standard input), `--json`, `--dataset-json`, `--output-file`, `--example`, `--wait`, `--timeout` (default `3m`, only used with `--wait`), `--dry-run`.

```bash
# answer the questions
newrelic aimonitoring playground run

# from a file
newrelic aimonitoring playground run --file run.yaml
newrelic aimonitoring playground run --file run.yaml --wait --timeout 5m

# only check, and print what would be sent
newrelic aimonitoring playground run --dry-run

# print a correct config to start from
newrelic aimonitoring playground run --example > run.json
```

The config of a file is checked before anything is sent, and every problem is listed with its place (for example `variants[0].messages[1].role`) and a "did you mean" for names that are almost right. Limits: up to 5 variants and 5 inputs, 1 to 11 messages of up to 40,000 characters per variant, and a `user` message in every variant. Exit codes are the same as `playground results`.

### `aimonitoring playground models` - List the models a run can use

> **Needs access that customer API keys do not have yet.** `providerType` and `actor.aiMonitoring.modelsForProvider` are hidden from User API keys. Until then the command says so (`failed to list models: listing models isn't available for your API key yet. ...`) instead of printing NerdGraph's `Cannot query field` error, and `playground run` still works: you type the model id or pick one you used before. The command is written but not yet tested against a live account, because of that access.

Lists the models of the account's model providers, with capabilities and parameters (such as temperature) and their limits. Expired models and the provider types the UI hides are left out.

**Flags:** `--provider-name`, `--provider-type`.

```bash
newrelic aimonitoring playground models
newrelic aimonitoring playground models --provider-name my-openai
newrelic aimonitoring playground models --provider-type OPENAI
```

With only `--provider-type` the providers are not read, so entries have no `providerId`. A run's variation needs the `providerId` of the provider you saved, so use `--provider-name` or no flag to find it.

### `aimonitoring events` - Query AI Monitoring telemetry

Runs a NRQL `SELECT` against one of the NRDB event types reported for AI Monitoring, selected via `--type`:

| `--type`                       | NRDB event                 |
| ------------------------------ | -------------------------- |
| `summary` (default, **major**) | `LlmChatCompletionSummary` |
| `message` (**major**)          | `LlmChatCompletionMessage` |
| `embedding`                    | `LlmEmbedding`             |
| `feedback`                     | `LlmFeedbackMessage`       |
| `tool`                         | `LlmTool`                  |
| `agent`                        | `LlmAgent`                 |
| `vectorsearch`                 | `LlmVectorSearch`          |
| `vectorsearchresult`           | `LlmVectorSearchResult`    |

**Other flags:** `--select` (NRQL `SELECT` clause, default `*`), `--where` (optional NRQL `WHERE` clause), `--since` (default `1 day ago`), `--limit`.

```bash
newrelic aimonitoring events --type summary --select "count(*), average(duration)" --where "error is true" --since "1 day ago"
```

## More Query Examples

```bash
# token usage from LlmChatCompletionSummary
newrelic aimonitoring events --type summary --select "response.usage.completion_tokens, response.usage.prompt_tokens, response.usage.total_tokens"
```

```bash
# message content from LlmChatCompletionMessage
newrelic aimonitoring events --type message --select "content"
```

> If `content` comes back empty, it's likely because the APM agent has content recording turned off — many customers disable it by default to avoid capturing sensitive prompt/response text.

## Directory Structure

```
internal/aimonitoring/
├── README.md                        # This file
├── command.go                       # Root command
├── command_events.go                # events command
├── command_application.go           # application search command
├── command_dataset_search.go        # dataset search command
├── command_dataset_create_csv.go    # dataset create-csv command
├── command_dataset_create_json.go   # dataset create-json command
├── command_dataset_delete.go        # dataset delete command
├── command_dataset_delete_version.go # dataset delete-version command
├── command_dataset_records.go       # dataset records command
├── helpers.go                       # shared helpers (confirmation prompt)
├── command_dataset_version_list.go  # dataset-version list command
├── command_playground.go            # playground command group
├── command_playground_results.go    # playground results command
├── command_playground_history.go    # playground history command
├── command_playground_config.go     # playground config command
├── command_playground_evaluators.go  # playground evaluators command
├── command_playground_run.go        # playground run command
├── command_playground_models.go     # playground models command
├── command_model_provider_list.go   # model-provider list command
├── playground_results.go            # results polling, completeness rules, blob decoding
├── playground_history.go            # history listing, filters, variants and variable names
├── playground_config.go             # stored run config -> run input, output file
├── playground_evaluators.go         # managed and custom evaluators of the account
├── playground_run.go                # run file checks, playground entity, run mutation
├── playground_runconfig.go          # readable run config: checks and suggestions
├── playground_wizard.go             # interactive run: the questions and the run/save/edit menu
├── playground_wizard_params.go      # model settings: defaults and ranges
├── playground_wizard_datasets.go    # dataset, version and record pickers
├── playground_pastmodels.go         # models used with a provider in earlier runs
├── playground_prompter.go           # terminal prompts
├── playground_models.go             # providers and models of the account
├── entity_search.go                 # paginated EntityManagement entitySearch helper
├── command_test.go
├── command_events_test.go
├── command_application_test.go
├── command_dataset_search_test.go
├── command_dataset_create_csv_test.go
├── command_dataset_create_json_test.go
├── command_dataset_delete_test.go
├── command_dataset_delete_version_test.go
├── command_dataset_records_test.go
├── command_dataset_version_list_test.go
├── playground_results_test.go
├── playground_results_filter_test.go
├── playground_history_test.go
├── playground_config_test.go
├── playground_run_test.go
├── playground_runconfig_test.go
├── playground_wizard_test.go
├── playground_wizard_flow_test.go
├── playground_models_test.go
├── playground_evaluators_test.go
└── command_model_provider_list_test.go
```

## Additional Resources

- [Introduction to AI Monitoring](https://docs.newrelic.com/docs/ai-monitoring/intro-to-ai-monitoring/)
- [New Relic CLI Overview](https://github.com/newrelic/newrelic-cli)
