---
title: Metadata
description: Descriptive manifest metadata fields.
---

The top-level `name` identifies the [project](/concepts/environments/). The optional `metadata` block describes it.

```yaml
metadata:
  description: Example environment
  owner:
    name: Platform
    email: platform@example.com
  labels:
    team: platform
```

| Field | Required | Description |
| --- | --- | --- |
| `description` | No | Short description of the environment. |
| `owner.name` | No | Owner name. |
| `owner.email` | No | Owner email. |
| `labels` | No | Free-form string labels. |
