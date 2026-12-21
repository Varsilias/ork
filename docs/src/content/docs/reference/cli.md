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
ork init [--file ork.yaml] [--name my-project] [--force]
```

Creates a starter manifest. By default, `init` writes `ork.yaml` and refuses to overwrite an existing file.

Flags:

- `--file`, `-f`: manifest path, default `ork.yaml`
- `--name`: project name to write into the manifest, defaulting to the manifest directory name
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
ork down --env-id <id> [--file ork.yaml] [--param key=value] [--params-file path] [--ignore-not-found] [--force]
```

Destroys an environment from persisted state.

`down` still needs the manifest today so ork can load the state backend and runner topology.

`down` accepts the same `--param` and `--params-file` inputs as `up`, so runner and component environment pointers can be resolved during teardown.

By default, missing environment state is an error. Use `ork down -e pr-128 --ignore-not-found` for repeatable cleanup in CI. The flag only skips teardown when the backend reports no saved state for that project and environment. Invalid state, access errors and teardown failures still return a non-zero exit code.

Use `--force` only when repeated teardown attempts are stuck. Force mode skips per-component teardown failures, continues with the remaining components, deletes the environment state bundle at the end, and reports skipped failures with a non-zero exit code. It does not guarantee external resources were deleted.

## environments list

```sh
ork environments list [--file ork.yaml] [--all] [--output table|json] [--param key=value] [--params-file path]
```

Use `ork env ls` as a shorthand. No environment ID is required.

ork reads the manifest to resolve the [state backend](/reference/state-backends/) and lists saved environments in environment ID order. The list defaults to the [current project](/concepts/environments/). Use `--all` to include other projects in the same local directory or S3 prefix.

```sh
ork env ls
ork env ls --all -o json
ork environments list -f team.yaml --params-file team.env
```

The table shows the environment, project, recorded component count, counts by component status and last update time. Failed or interrupted runs remain visible while their state exists. Listing reads saved checkpoints without contacting runners or checking live resources.

JSON output is an array of summaries with `env_id`, `project`, `components`, `status_counts`, `created_at` and `updated_at`. An empty result is `[]`. Both formats omit outputs, adapter payloads and artifacts.

If a state document is unreadable or its project or environment ID disagrees with its location, the command fails before printing a partial list.

## state inspect

```sh
ork state inspect --env-id <id> [--file ork.yaml] [--output table|json | --get <component>.outputs.<name>] [--param key=value] [--params-file path]
```

Inspects persisted state for an environment.

`--param` and `--params-file` resolve manifest inputs used by state backend authentication or configuration.

The table view intentionally avoids outputs, payloads, and artifact contents.

### Read a single output

Use `--get` with a component output reference, without the `${...}` wrapper. The command prints the saved value followed by a newline.

```sh
ork state inspect -e pr-128 --get gateway.outputs.url
port=$(ork state inspect -e pr-128 --get web.outputs._meta.ports.services.web.80)
```

A missing component or output returns a non-zero exit code. An empty saved value succeeds. [Sensitive outputs](/concepts/outputs/#sensitive-outputs) are unavailable because ork never saves them. Use `--get` on its own without `--output`.

## version

```sh
ork version
```
