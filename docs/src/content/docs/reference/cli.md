---
title: CLI
description: Current ork command reference.
---

## Global

```sh
ork --debug <command>
```

`--debug` enables debug logging.

Most examples use the long flags. Short aliases are available for common options such as `-e` for `--env-id`, `-f` for `--file`, and `-o` for `--output` on `environments list` and `state inspect`.

## init

```sh
ork init [--file ork.yaml] [--id my-project] [--force]
```

Creates a starter manifest. By default, `init` writes `ork.yaml` and refuses to overwrite an existing file.

Flags:

- `--file`, `-f`: manifest path, default `ork.yaml`
- `--id`: manifest metadata ID, defaulting to the current directory name
- `--force`: overwrite an existing manifest

## up

```sh
ork up --env-id <id> [--file ork.yaml] [--param key=value] [--params-file path] [--reapply]
```

Applies the manifest for an environment.

Flags:

- `--env-id`, `-e`: required environment ID
- `--file`, `-f`: manifest path, default `ork.yaml`
- `--param`: repeatable key-value input
- `--params-file`: YAML or env parameter file
- `--reapply`: rerun components already marked applied

When both `--params-file` and `--param` provide the same key, the CLI `--param` value wins.

## down

```sh
ork down --env-id <id> [--file ork.yaml] [--param key=value] [--params-file path] [--force]
```

Destroys an environment from persisted state.

`down` still needs the manifest today so ork can load the state backend and runner topology.

`down` accepts the same `--param` and `--params-file` inputs as `up`, so runner and component environment pointers can be resolved during teardown.

Use `--force` only when repeated teardown attempts are stuck. Force mode skips per-component teardown failures, continues with the remaining components, deletes the environment state bundle at the end, and reports skipped failures with a non-zero exit code. It does not guarantee external resources were deleted.

## environments list

```sh
ork environments list [--file ork.yaml] [--all] [--output table|json] [--param key=value] [--params-file path]
```

Use `ork env ls` as a shorthand. No environment ID is required.

ork reads the manifest to resolve the [state backend](/reference/state-backends/) and lists saved environments in environment ID order. By default, the saved manifest ID must match `metadata.id`. Manifests with the same ID share a listing, including manifests that omit the ID. Use `--all` to include other manifest IDs in the same local directory or S3 prefix.

```sh
ork env ls
ork env ls --all -o json
ork environments list -f team.yaml --params-file team.env
```

The table shows the environment, manifest, recorded component count, counts by component status and last update time. Failed or interrupted runs remain visible while their state exists. Listing reads saved checkpoints without contacting runners or checking live resources.

JSON output is an array of summaries with `env_id`, `manifest_id`, `components`, `status_counts`, `created_at` and `updated_at`. An empty result is `[]`. Both formats omit outputs, adapter payloads and artifacts.

If a state document is unreadable or its environment ID disagrees with its location, the command fails before printing a partial list.

## state inspect

```sh
ork state inspect --env-id <id> [--file ork.yaml] [--output table|json] [--param key=value] [--params-file path]
```

Inspects persisted state for an environment.

`--param` and `--params-file` resolve manifest inputs used by state backend authentication or configuration.

The table view intentionally avoids outputs, payloads, and artifact contents.

## version

```sh
ork version
```
