## Node Agent sender

The Node Agent now has a separate `send-unified` command and a strict
`UnifiedEvent` schema. It uses a dedicated HTTPS config pointing exactly to
`/internal/unified/session-event`, signs the exact JSON body with the existing
Ed25519 key, refuses redirects, verifies the configured CA, and requires the
response to include `observation_only=true`.

Example invocation:

    ovl-node-agent send-unified --config /etc/ovl-unified-node-agent.json < event.json

The sender does not generate or rotate `event_id` or `session_uuid`; the
protocol adapter/spool must persist them. This is intentional so retries keep
the same event identity and reconnects get a new session generation. No agent
has been installed or configured on GER1/GER2.
