# Future direction

**Proposal.** Today the standalone CLI coordinates lifecycle operations. [The orkd entrypoint](../../cmd/orkd/main.go) is a placeholder. The commands and capabilities below describe a future managed mode. Standalone `ork` remains supported without a service or agent.

The goal is for an environment to outlive the job or coding agent that created it. A teammate should be able to find it, discover its endpoints, extend its lifetime and tear it down even after the original checkout disappears.

## Phase 1 · Lifecycle foundations and adapter coverage

Add a small number of adapters that represent meaningfully different lifecycle shapes. Candidates should be chosen for what they teach the orchestration model, not simply for ecosystem coverage.

Useful categories include:

- another infrastructure tool with external or local state;
- a service deployment tool with update and health semantics;
- a cloud API workflow with long-running asynchronous operations;
- a data/bootstrap tool whose teardown is partial or intentionally absent.

Each adapter should define:

- supported source modes;
- required runner capabilities and native tools;
- apply, reapply, and destroy semantics;
- declared outputs and sensitive-output behavior;
- operational payload and artifacts required for recovery;
- minimum compatible tool versions;
- failure checkpoints and retry expectations.

The goal is not to accumulate integrations rapidly. It is to make the adapter contract strong enough that future adapters fit without weakening teardown guarantees.

### Recover without the original checkout

Today [down](../../internal/orchestration/down.go) still reads the manifest for the project, backend, inputs, runner connections and component environment. Before automating cleanup, define a versioned execution record that can reconstruct those dependencies. Capture enough information before each external side effect to recover a partial apply.

Record the project, environment ID, creation identity, manifest revision, ordered component checkpoints, adapter versions and payloads, runner targets, cleanup hooks, required artifacts and references to credentials or secrets. Keep credentials out of the record. Use durable references for any source or configuration needed again. Reject unattended cleanup when a required dependency exists only on an ephemeral worker.

Prove recovery by removing the original checkout, restarting the coordinator and completing teardown from another authorized session. Test interrupted apply and destroy as well as successful runs.

## Phase 2 · orkd and environment lifetimes

Run the existing lifecycle engine behind an authenticated API. The CLI and API share planning, checkpointing and teardown behavior. Provide a built-in durable state backend for a basic installation and retain references to configured external backends where appropriate.

- Maintain a registry keyed by project and environment ID, with a unique creation identity for each lifetime. Record owner, creation time, expiry, operation history and structured events.
- Authorize listing, inspection, extension and mutation by project and environment. Serialize conflicting operations, including scheduled cleanup, across workers and coordinator restarts.
- Accept a manifest when provisioning. Resolve subsequent listing, inspection, extension and teardown from the registry. A changed definition or new apply may still require a manifest.
- Make TTL expiry part of the first managed release. A caller disappearing must not leave cleanup dependent on a CI callback.

### Example managed workflow

The following CLI is illustrative. Assume the client is connected to orkd and the initial manifest names the project `storefront`.

```sh
ork up -e pr-128 --ttl 48h
```

From another authorized machine without a checkout, the project flag could select the registered project.

```sh
ork env ls --all
ork state inspect -p storefront -e pr-128
ork extend -p storefront -e pr-128 --ttl 24h
ork down -p storefront -e pr-128
```

Here `-p` addresses an existing project. Standalone project identity continues to come from the manifest or its directory. Report the resulting absolute expiry on creation and extension. Define whether an extension adds to the current deadline or sets a new duration from now before stabilizing the flag.

### Expiry and recovery

Persist an absolute deadline and creation identity before starting work. Scan for overdue records after restarts. When a deadline arrives, acquire the environment lock and recheck the deadline, identity and current operation. An old timer must never destroy a replacement environment. An accepted extension supersedes pending cleanup. Once teardown starts, reject extensions and report that cleanup is underway.

If apply is still running, coordinate cancellation at a safe checkpoint before teardown. Run ordinary reverse-order cleanup, including [published secret cleanup](../design/secret-providers.md). Keep state and artifacts on failure, retry transient failures with bounded backoff and surface unresolved cleanup to the owner. Never turn expiry into forced state deletion. Keep a history of the outcome after the active bundle is removed.

A useful acceptance test is to terminate the creating CI job, restart orkd, extend one environment and let another expire. Verify that only the expired creation is removed and that an unreachable runner leaves a recoverable record.

## Phase 3 · Runner agents

Start with a versioned CLI invoked on demand through the existing transport, including SSH. Both standalone ork and orkd can invoke it. Keep shell execution available for adapters that do not need agent capabilities.

Instead of every adapter assembling native shell commands itself, an adapter can invoke a typed agent command through the runner transport. The agent then performs the operation inside the runner's network, filesystem, and provider-auth context.

Conceptually:

```text
control plane or local ork
  -> lifecycle engine
    -> adapter
      -> runner transport
        -> agent CLI
          -> native tool or provider API
```

Examples of agent responsibilities:

- inspect runner capabilities and native tool versions;
- stage or validate component source;
- execute typed Terraform, Compose, cloud, or script operations;
- use provider SDKs without moving credentials to the control plane;
- stream structured progress and diagnostics;
- return outputs, payload metadata, and artifact declarations;
- support cancellation and operation timeouts;
- report a stable machine-readable protocol version.

### Secrets on the runner

Use the agent to resolve [secret references and published outputs](../design/secret-providers.md) inside the selected runner’s identity and network context. Start with reads using ambient authentication. Later, allow a producer to publish directly to the user’s store and a consumer on another runner to resolve the saved reference. Negotiate these capabilities before execution. A runner lacking support must fail closed.

### Automatic installation

Agent bootstrap should be explicit and auditable even when automatic:

1. Detect runner operating system and architecture.
2. Select a version compatible with the invoking Ork release.
3. Download from a trusted release source or use an existing cached binary.
4. Verify checksum and, when available, signature or provenance.
5. Install into an Ork-owned directory without modifying unrelated system tools.
6. Run a capability and protocol handshake before lifecycle work begins.

Offline and restricted runners should be able to use a preinstalled agent or a configured artifact mirror. Automatic installation must not silently require root access.

### Why agents come later

The current shell-based runner model is operationally simple and exposes real adapter requirements. Building agents after several adapters exist lets the protocol reflect observed common operations instead of mirroring one adapter's assumptions.

Agents should reduce runner setup and improve typed operations, but they must not erase the runner boundary. Provider SDK calls performed by an agent still use runner-local identity and network access.

## Phase 4 · Health, telemetry and drift

Start with orkd periodically invoking one-shot agent checks. Collect supported runtime observations automatically and run explicitly configured application probes from the appropriate network. Consolidate results by project, environment, component and runner. Show timestamps and sources so an operator can distinguish a stale observation from a recent failure.

| View | Question | Source |
| --- | --- | --- |
| Desired | What should exist? | Versioned environment definition and declared checks |
| Applied | What did ork last do? | Durable lifecycle checkpoints, outputs and resource identities |
| Observed | What is running now? | Timestamped agent probes and adapter observations |

For example, a Compose API can be applied successfully, fail its health check and still be running the intended image. A healthy frontend can be running an unexpected image. Show health and drift separately. An unreachable runner means the observation is stale or unknown. A completed seed script has no ongoing service health to check.

Expose last check time, endpoint discovery, resource usage where available, and consolidated diagnostics through inspection and the API. Keep observations separate from teardown records. Scope access, redact sensitive data at the runner and bound retention. Avoid collecting raw process environments or unrestricted logs by default.

Consider a persistent agent later for outbound-only networks, streaming telemetry or lower detection latency. Validate the need against the cost of operating a long-lived process.

## Phase 5 · Optional reconciliation

Start by reporting drift and the evidence behind it. Let adapters declare which differences they can detect and which repairs are safe to repeat. Require explicit opt-in for automatic changes. Developers may have modified a running environment intentionally.

Before repair, confirm the observation is fresh, the definition and creation still match, and teardown is not pending. Use the same operation lock and event history as manual changes. Bound attempts and surface persistent failures. Never infer permission to recreate a resource from a failed health check alone.

Webhooks, broader scheduling, organization policies and a dashboard can build on the same API as the product matures.

## Invariants across all phases

- Existing tools remain first-class; Ork coordinates rather than replaces them.
- Components execute in their selected runner context.
- State-backend authentication belongs to the Ork control process.
- Runner and provider authentication remain scoped to the runner.
- Persisted state stores operational facts, not reusable credentials.
- Every successful apply path must define a credible teardown or explicitly document why it cannot.
- The control plane, CLI, and agents share lifecycle contracts rather than implementing subtly different behavior.
- Protocol and persisted-state changes require versioning and migration rules.

## Open design questions

- One general agent CLI versus a small family of adapter-specific agent CLIs.
- Whether native tools remain external dependencies or selected agents bundle libraries/SDKs.
- How agent and adapter versions negotiate compatibility.
- How bootstrap works for hosts without outbound internet access.
- How signed releases, checksums, mirrors, and rollback are managed.
- Which operations need streaming RPC semantics rather than one-shot CLI execution.
- How the control plane delegates runner identity without storing long-lived credentials.

These questions should be answered through prototypes and adapter experience before the protocol is declared stable.
