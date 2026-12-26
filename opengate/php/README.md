# PHP integration

Shared PHP helpers should resolve a node by immutable RAS ID and verified private source IP. Do not resolve identity from mutable display names or hardcoded ger1/ger2 labels. Keep protocol-specific behavior explicit and testable.
