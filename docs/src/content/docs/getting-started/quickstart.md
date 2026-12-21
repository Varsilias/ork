---
title: Run your first environment
description: Create, inspect and tear down a local environment using the ork CLI and a shell.
---

Run a local script, capture its output and follow the environment through teardown. You’ll need a shell on macOS or Linux. No cloud account or containers are required.

## 1. Install ork

On macOS with Homebrew, run

```sh
brew install orkhq/tap/ork
```

On Linux or macOS, you can also use the installer.

```sh
curl -fsSL https://tryork.dev/install | sh
```

Run `ork version` to verify your installation. See [installation options](/getting-started/installation/) for custom paths and source builds.

## 2. Create a manifest

Start in an empty directory.

```sh
ork init --name hello
```

Open the generated `ork.yaml`. The `setup` component runs a shell script on your machine. It writes a message to `$ORK_OUTPUT_ENV`, then a hook prints the captured value.

The project name is `hello`. You’ll give this particular run its own environment ID, `demo`.

## 3. Bring it up

```sh
ork up -e demo
```

Look for `hello from ork` followed by `Apply complete!`. Two directories now exist in your project.

| Path | What it holds |
| --- | --- |
| `.ork/hello/demo/` | State used for inspection, recovery and teardown |
| `ork/hello/demo/setup/` | The script and its output file on the local runner |

## 4. Inspect the result

```sh
ork state inspect -e demo
```

Find `setup` in the table. Its status should be `applied` and its stage should be `post_apply`. The table omits output values and artifact contents.

If a step failed, follow the [recovery guide](/concepts/state-and-recovery/) before continuing.

## 5. Tear it down

```sh
ork down -e demo
```

The final hook prints a goodbye. After successful teardown, ork removes `.ork/hello/demo/`.

The manifest and the script work directory remain. For scripts that create resources, add [destroy hooks](/concepts/lifecycle-hooks/) to handle cleanup.

## Try a second tool

[Run Docker Compose](/guides/docker-compose/) and pass a published port to a health check, or [use Terraform](/guides/terraform/) to provision infrastructure.
