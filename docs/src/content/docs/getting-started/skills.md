---
title: Agent skills
description: Install ork skills in your repository and ask a coding agent to migrate a workflow, inspect a preview or run tests in a fresh environment.
---

Give your coding agent the context it needs to adopt ork, start environments, discover services and clean up after a task.

## Install in your repository

From the repository root, run the [skills CLI](https://github.com/vercel-labs/skills) with Node.js and npm installed.

```sh
npx skills add orkhq/ork
```

If prompted, select your coding agent and choose project scope. Run `npx skills list` to check the installation.

| I want to… | Use |
| --- | --- |
| Bring an existing workflow into ork | `$ork-migrate` |
| Assess whether my stack can run in parallel | `$ork-migrate` |
| Start an environment for a coding task | `$ork` |
| Discover endpoints or investigate a failed run | `$ork` |

To install just one skill, run the corresponding command.

```sh
npx skills add orkhq/ork --skill ork-migrate
npx skills add orkhq/ork --skill ork
```

For Codex, the skills live under `.agents/skills/`. To start an environment, [install the ork CLI](/getting-started/installation/) and the tools your workflow uses, such as Docker Compose.

## Adopt an existing workflow with `$ork-migrate`

Suppose your storefront uses Compose for Postgres and Redis, a seed script for test data and a shared staging database. Start by asking the agent to identify what each developer can safely run in isolation.

```text
Use $ork-migrate to trace make dev and our integration test job.
Can two developers run this stack on the same host? Check ports,
volumes and database names. Show me what would go into ork.yaml
and what should stay shared. Don't edit files or start services yet.
```

Once you know which services are disposable, ask for a working manifest.

```text
Use $ork-migrate to create ork.yaml for the storefront project.
Reuse compose.yaml for local Postgres and Redis. Wait for Postgres
to accept connections, then run scripts/seed.sh against its assigned
local port. Keep staging out of the workflow and preserve make dev.
Verify with a temporary local environment and tear it down afterwards.
```

Review the generated [manifest](/reference/manifest/). Check that `name: storefront` stays stable across checkouts, the seed step depends on readiness, and the database address comes from the local stack. A successful `ork env ls` confirms that ork can read the manifest and backend. Running the seed step tests the connection.

## Work with environments using `$ork`

### Find a preview

Use a read-only prompt when you need a connection detail or want to understand what ran.

```text
Use $ork to find pr-128 in the storefront project. Which runner
hosts the web service, and what host port did it publish for port 80?
Use saved state only. Don't print secrets or change the environment.
```

The agent can use [`ork env ls` and `ork state inspect`](/reference/cli/#environments-list) to answer. A recorded port tells you where to connect. To check whether the service is still responding, ask for a health check from the appropriate network.

### Run an isolated test

```text
Use $ork to start a fresh local storefront environment for this branch.
Run npm run test:integration against its web service. Save the test
report outside the environment and tear down only the environment
you created, even if the tests fail. Tell me which tests failed.
```

### Investigate a failed teardown

```text
Use $ork to inspect the failed teardown of storefront/pr-128.
Identify the last recorded stage and the runner involved. Explain
what to check before retrying. Leave the state and resources intact.
```

Keep the [state bundle](/concepts/state-and-recovery/) until cleanup succeeds. If a project has several manifests, include the file path in the prompt. For example, “Use `-f ops/preview.yaml` throughout.” Different projects can have the same environment ID.
