---
title: State and Recovery
description: How ork persists progress and recovers from failures.
---

ork stores operational state so it can recover from interrupted or failed runs.

State is not a secret store. It records handles needed for recovery and teardown: component names, runners, work directories, adapter payloads, outputs that are safe to persist, lifecycle status, and artifacts.

## Inspect a stopped run

Use the original manifest and environment ID. For the [quickstart](/getting-started/quickstart/), run

```sh
ork state inspect -e demo
```

Read the status and stage together. Check the original command output for the error before retrying.

| Last recorded result | What to do |
| --- | --- |
| Failed during apply | Fix the cause and retry `ork up -e demo`. Check for partially created resources first. |
| Failed during destroy | Restore access to the runner or fix the failed cleanup step, then retry `ork down -e demo`. |
| Applied successfully | Keep the state bundle until you’re ready to tear the environment down. |

## Status and stage

Each component records both a `status` and a `stage`.

Common statuses:

- `applying`
- `applied`
- `destroying`
- `destroyed`
- `failed`

Common stages:

- `config`
- `pre_apply`
- `apply`
- `outputs`
- `artifacts`
- `post_apply`
- `pre_destroy`
- `destroy`
- `post_destroy`

The status says what happened. The stage says where it happened.

## Retry an apply

By default, `ork up` skips components already marked `applied` and rehydrates their non-sensitive outputs for downstream interpolation.

Use `--reapply` to run already-applied components again:

```sh
ork up --env-id demo --reapply
```

## Teardown and cleanup

Destroy-side failures block `up` until cleanup finishes.

After every component and post-destroy hook succeeds, `ork down` deletes the environment state bundle.

If teardown fails before completion, state is kept so the next `down` can retry.

The [script adapter](/adapters/script/) leaves its work directory in place. Use destroy hooks to clean up resources your script creates.

:::caution[Force can discard recovery state]
If repeated teardown attempts are stuck, `ork down --force` skips per-component teardown failures and continues destroying the remaining components. At the end it deletes the environment state bundle and returns a non-zero error summarizing the skipped failures. Use this as a last resort: skipped components may still have external resources.
:::

## Why teardown still needs the manifest

Today, `ork down` needs the manifest for two pieces of live configuration that are intentionally not copied wholesale into state:

- how to locate and authenticate to the configured state backend
- how to reach each referenced runner and establish its provider context

Persisted state supplies the component order, adapter payloads, non-sensitive outputs, destroy hooks, and artifacts needed for teardown. The manifest supplies the current connection and identity configuration. Keeping those responsibilities separate prevents ork state from becoming a credential store.

This is a current CLI architecture constraint, not the intended final recovery experience. The planned ork daemon and managed state backend will retain the environment's sanitized execution topology and resolve state and runner identities from the control plane. Teardown initiated through that service will not require the original manifest checkout. Local, standalone CLI workflows may continue to use the manifest as their configuration source.
