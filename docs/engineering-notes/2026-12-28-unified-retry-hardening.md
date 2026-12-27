# OVL Unified Durable Spool — bounded retry hardening

Date: 2026-12-28
Scope: OpenGate source tree only; shadow-only Node Agent code.

## Change

`DrainUnified` now invokes `sendUnifiedWithRetry` for each pending event. The
retry policy is bounded to four total attempts with exponential backoff:
250 ms, 500 ms, then 1 s (maximum delay 2 s). Context cancellation stops the
wait immediately. The spool's existing single-drainer `flock` remains in
force. Events are still acknowledged only after a strict positive
`ok=true` and `observation_only=true` response.

## Retry classification

Retry:
- transport errors implementing `net.Error`;
- HTTP 408, 425, 429 and 5xx.

Do not retry:
- other HTTP 4xx statuses;
- TLS unknown-authority, hostname and invalid-certificate errors;
- malformed response JSON;
- a response that does not confirm shadow-only observation;
- local config, key-loading or event-validation errors.

Each retry preserves `EventID`, `SessionUUID` and the serialized event. The
request nonce and signature timestamp are refreshed by `SendUnified` for each
attempt, preserving replay protection without changing event identity.

## Tests and verification

Added `internal/nodeagent/unified_retry_test.go` covering transient recovery,
identity stability, permanent 403 behavior, cancellation, status-class policy
and the four-attempt cap. Verification on OpenGate:

- `go test -race ./...` — passed.
- `go vet ./...` — passed.
- `go build -trimpath -o /tmp/ovl-node-agent-unified-retry ./cmd/ovl-node-agent` — passed.
- `go build -trimpath -o /tmp/statusapi-unified-retry ./cmd/statusapi` — passed.
- `freeradius.service` and `ovl-wg-api.service` remained active; neither was restarted.

## Operational boundary

No GER1/GER2 access or changes in this stage. No node enrollment, agent
installation, hook/poller modification, live auth/quota/accounting change or
production traffic cutover. PR #1 remains Draft and unmerged. The OpenGate source directory has no
`.git` metadata, so files were synchronized explicitly through the GitHub
contents API. A fresh shallow clone of the PR branch subsequently passed
`go test -race ./...`, `go vet ./...`, and both Node Agent and Status API
builds. This confirms clean-clone buildability at the audited commit; it does
not authorize deployment, enrollment or merge.

## Lost-response test

`TestDrainUnifiedRetriesWhenServerCommitsButResponseIsLost` uses a TLS test
endpoint that records the first event as committed, then drops the connection
before the response reaches the client. The drainer retries the same event
identity, receives a duplicate shadow acknowledgement, and only then removes
the spool file. This exercises the client-side response-loss window and
confirms that the queue is not acknowledged on an ambiguous first attempt.
The server-side SQL ledger's duplicate-event and changed-payload conflict
behavior is separately covered by the unified-session SQL integration test.

## Repository baseline restoration

The first clean-clone attempt exposed missing root module metadata and 61
baseline Go source/test files in the PR branch. Those files were restored
from the verified OpenGate source tree, including `go.mod` and `go.sum`.
An incomplete duplicate `opengate/internal/nodeagent/unified.go` fragment
was removed because the canonical implementation is under
`internal/nodeagent` and the duplicate prevented `go test ./...` from
compiling. Connector-added annotation artifacts were stripped from all
affected source/document files. A fresh clone then passed race tests, vet and
both required builds at commit `c70ca80f078d2a6c0f314242956ad67f602cb6da`.
