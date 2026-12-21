---
name: ork-migrate
description: Adopt Ork in an existing repository or extend a partial migration. Use when asked to turn existing development, preview or CI setup into an ork.yaml, map dependencies, or assess whether a stack can run in parallel. For routine operations on an existing manifest use the ork skill. Database schema migrations alone are unrelated.
---

# Adopt Ork

Keep the project's existing tools and entrypoints working. Give the team a repeatable way to start, check and remove one environment. For an assessment request, provide the mapping and blockers without editing or provisioning.

## Find the real startup path

- Read project guidance, onboarding docs, existing Ork files and the CI job or task target that actually starts the requested workload. Follow invoked scripts into Compose, infrastructure modules, fixtures and readiness checks. In a monorepo, scope discovery to the relevant service and its dependencies.
- Record the working directory, required tools, input names, outputs consumed downstream and teardown behavior. Use example configuration and variable names. Keep credential values out of the manifest, logs and handoff.
- Classify each dependency as disposable per environment, shared, or unresolved. Leave shared services and established infrastructure outside the destroy graph. Pass their endpoints as inputs. If ownership is unclear, continue with the disposable subset and flag the decision before mutating anything shared.
- Identify collisions across two simultaneous runs. Check host ports, bind mounts, fixed container or volume names, databases, queues, DNS names and Terraform state keys. Independent Ork state alone cannot isolate these.

## Implement the smallest useful migration

Read [Manifest patterns](references/manifest.md) for the supported source shapes, examples and adapter constraints. Check the installed version with `ork version` and `ork --help` when available. In the Ork source tree, verify uncertain behavior against the parser and adapters.

1. Extend the appropriate manifest or create `ork.yaml` in the documented working directory. Preserve existing edits and the effective project name. For new projects, set a stable top-level `name` so checkouts in different directories agree. Give independent projects in the same directory distinct names. Never overwrite a manifest with `ork init --force` as a migration shortcut.
2. Prefer the native adapter that owns the resource lifecycle. Keep related Compose services together. Use scripts for the remaining setup, waits and tests. Make ordering explicit with `depends_on` and wire dynamic outputs into consumers. Wait for readiness before dependent work.
3. Use local execution and local state for a single-machine workflow unless the project needs another topology. For separate CI jobs, establish how they retain the same state, runner access, manifest revision and parameters. Never point a rehearsal at a shared deployment's state.
4. Keep edits additive. Add narrow ignores for generated state and work directories after checking tracked paths. Document prerequisites, the launch directory, required input names, verification and teardown commands in the project's existing instructions. Preserve the prior workflow unless replacement was requested.

## Verify and hand off

- Parse YAML with available tooling. Check referenced files from the launch directory, staging destinations, runner names, dependency cycles, output declarations, adapter capabilities and cleanup paths. For Compose, validate the staged configuration with `docker compose -f <file> config --quiet` when available. Avoid printing resolved credentials.
- `ork env ls -f ork.yaml -o json` exercises manifest loading and state access only. Use it for an authorized backend. A successful list cannot validate a component graph. The current CLI has no `ork validate` or `ork plan`.
- Inspect all executable sources, hooks and targets before running them. If a disposable smoke test is within scope, choose a fresh valid ID such as `check-<random-hex>`, check the project with `ork env ls` and verify external resource names, then run `ork up -e <id>`, `ork state inspect -e <id>` and the project's actual acceptance check. Record the project and environment ID. Use the same directory, file and parameter flags throughout. Verify parallelism with a second ID only when warranted and authorized.
- When finished, run `ork down -e <id>` only for test environments created here, unless asked to retain them. Confirm removal and check for leftovers. If apply fails, inspect the recorded stage and partial effects before cleanup. Preserve failed teardown state and report the next safe recovery command. Never automate forced cleanup.
- If execution requires unapproved cloud spend, remote changes, destructive operations or unavailable credentials, stop at static checks for that part. Report exactly what was exercised, the files changed, shared dependencies left untouched and any remaining isolation risks.
