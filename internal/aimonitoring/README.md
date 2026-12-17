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
├── command_model_provider_list.go   # model-provider list command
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
└── command_model_provider_list_test.go
```

## Additional Resources

- [Introduction to AI Monitoring](https://docs.newrelic.com/docs/ai-monitoring/intro-to-ai-monitoring/)
- [New Relic CLI Overview](https://github.com/newrelic/newrelic-cli)
