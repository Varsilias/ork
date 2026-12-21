---
title: Metadata
description: Descriptive manifest metadata fields.
---

`metadata` is descriptive. It is not currently required for local execution.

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
