---
title: Manifest
description: The core ork manifest structure.
---

The manifest describes an environment: inputs, state backend, runners, and the components ork applies and destroys.

```yaml
version: ork/1.0

name: my-env

metadata:
  description: Example environment
  owner:
    name: Platform
    email: platform@example.com

state:
  backend: local
  config:
    path: .ork

inputs:
  image:
    type: string
    default: myapp:latest

runners:
  local:
    type: local
    config: {}

components:
  setup:
    type: script
    runner: local
    source:
      embedded: |
        echo "ready=true" >> "$ORK_OUTPUT_ENV"
    outputs:
      - name: ready
```

The manifest format is still alpha. Field names and adapter behavior may change before a stable release.

## Top-Level Fields

| Field | Required | Description |
| --- | --- | --- |
| `version` | Yes | Manifest version. Current examples use `ork/1.0`. |
| `name` | No | [Project name](/concepts/environments/). Defaults to the manifest directory name. Use 1–63 lowercase letters, digits or internal hyphens. |
| `metadata` | No | Description, ownership and labels. |
| `state` | No | State backend selection. Defaults to the local backend when omitted. |
| `inputs` | No | Named values that can be supplied by flags, params files, or defaults. |
| `runners` | Yes | Execution targets available to components. |
| `components` | Yes | Ordered component declarations. ork builds a dependency graph from this list. |

## Field Reference

- [Metadata](/reference/manifest/metadata/)
- [Inputs](/reference/manifest/inputs/)
- [State](/reference/manifest/state/)
- [Runners](/reference/manifest/runners/)
- [Components](/reference/manifest/components/)
- [Source and With Files](/reference/manifest/source-and-files/)
- [Env](/reference/manifest/env/)
- [Outputs](/reference/manifest/outputs/)
- [Hooks](/reference/manifest/hooks/)

Adapter-specific `config` fields are documented on each adapter page:

- [Script](/adapters/script/)
- [Docker Compose](/adapters/docker-compose/)
- [Terraform](/adapters/terraform/)
- [CloudFormation](/adapters/cloudformation/)
