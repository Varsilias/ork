---
title: Why ork exists
description: How ork coordinates your existing tools from provisioning through cleanup.
---

## Your environment spans multiple tools

Terraform creates a database. Compose starts the API. A script seeds test data and checks that the API responds. Each step needs something from the one before it.

With ork, you keep the module, Compose file and script. In one [manifest](/reference/manifest/), declare their dependencies, choose where each runs and pass [outputs](/concepts/outputs/) such as the database endpoint or published port to the next step.

## Shared environments become bottlenecks

One developer needs to reset the database. Another is halfway through a checkout test. If both depend on the same staging environment, someone has to wait.

Start a separate [environment](/concepts/environments/) for each task. ork scopes state, work directories and generated Compose project names to each instance. Use dynamic ports and separate databases or schemas wherever one run could change another’s data.

## Every environment needs a teardown path

When a review ends, the API needs to stop before its database disappears. ork walks the saved components in reverse order and calls each adapter’s cleanup operation. For resources created by custom scripts, define [destroy hooks](/concepts/lifecycle-hooks/) that remove what the script created.

## Failures need to be recoverable

If a CI worker loses its SSH connection halfway through teardown, the next job needs to know what remains. Keep [state and artifacts](/reference/state-backends/) somewhere both jobs can access. Restore runner access, inspect the last recorded stage and retry with the original manifest. ork skips components already marked destroyed.

Read [State and recovery](/concepts/state-and-recovery/) for retry behavior and [State security](/security/state-security/) for protecting stored artifacts.
