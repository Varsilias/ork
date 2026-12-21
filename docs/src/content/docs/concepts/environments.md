---
title: Environments
description: How ork identifies and manages environment instances.
---

An environment is one run of a manifest under a specific `env-id`.

The manifest describes the desired shape. The `env-id` identifies one concrete instance of that shape.

```sh
ork up --env-id pr-123
ork environments list
ork state inspect --env-id pr-123
ork down --env-id pr-123
```

The same manifest can be used for multiple concurrent environments as long as component adapters isolate names and work directories using the environment ID.

Use [`ork environments list`](/reference/cli/#environments-list) to find saved environments for the current manifest. Use `ork env ls --all` to see every manifest sharing the configured backend. The list reflects the last saved state, so a failed run can appear alongside successful ones.

## State Bundle

Each environment has a state bundle. The default local backend stores it at:

```text
.ork/<env-id>/
```

The bundle contains `state.json` and any artifacts that adapters need for teardown, such as Terraform state.

After a successful `down`, the environment state bundle is deleted.
