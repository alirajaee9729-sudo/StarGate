// Command ovl-wireguard-shadow-producer maps a read-only JSON export of
// forward-only WireGuard generation associations into Unified shadow events.
// By default it is a dry-run. --spool-dir opts into local durable enqueue only;
// this command has no network sender and cannot deliver events to OpenGate.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"ovl-rebuilt-api/internal/adapters/wireguard"
	"ovl-rebuilt-api/internal/nodeagent"
)

type input struct {
	NodeUUID    string                                  `json:"node_uuid"`
	AfterID     uint64                                  `json:"after_id"`
	UntilID     uint64                                  `json:"until_id"`
	NextAfterID uint64                                  `json:"next_after_id"`
	HasMore     bool                                    `json:"has_more"`
	Records     []wireguard.ShadowGenerationAssociation `json:"records"`
}

type output struct {
	Mode        string `json:"mode"`
	Mapped      int    `json:"mapped"`
	Enqueued    int    `json:"enqueued"`
	Delivery    bool   `json:"delivery"`
	NodeUUID    string `json:"node_uuid"`
	AfterID     uint64 `json:"after_id"`
	UntilID     uint64 `json:"until_id"`
	NextAfterID uint64 `json:"next_after_id"`
	HasMore     bool   `json:"has_more"`
}

func main() {
	fs := flag.NewFlagSet("ovl-wireguard-shadow-producer", flag.ExitOnError)
	spoolDir := fs.String("spool-dir", "", "optional isolated spool directory; omitted means dry-run")
	maxRecords := fs.Int("max-records", 5000, "maximum input records")
	_ = fs.Parse(os.Args[1:])
	if *maxRecords < 1 || *maxRecords > 50000 {
		fatal("max-records must be between 1 and 50000")
	}
	data, err := io.ReadAll(io.LimitReader(os.Stdin, 8*1024*1024+1))
	if err != nil || len(data) == 0 || len(data) > 8*1024*1024 {
		fatal("input is empty, unreadable, or exceeds 8 MiB")
	}
	var in input
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		fatal("input JSON is invalid")
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		fatal("input JSON contains trailing data")
	}
	if len(in.Records) > *maxRecords {
		fatal("input record count exceeds configured limit")
	}
	events, err := wireguard.BuildUnifiedShadowBatch(in.NodeUUID, in.Records)
	if err != nil {
		fatal("shadow batch rejected: " + err.Error())
	}
	if err := wireguard.ValidateShadowPage(in.AfterID, in.UntilID, in.NextAfterID, in.HasMore, in.Records); err != nil {
		fatal("pagination metadata is inconsistent")
	}
	result := output{Mode: "dry-run", Mapped: len(events), Delivery: false, NodeUUID: in.NodeUUID,
		AfterID: in.AfterID, UntilID: in.UntilID, NextAfterID: in.NextAfterID, HasMore: in.HasMore}
	if *spoolDir != "" {
		spool, err := nodeagent.NewUnifiedSpool(*spoolDir)
		if err != nil {
			fatal("spool initialization failed: " + err.Error())
		}
		for _, event := range events {
			mapped := nodeagent.UnifiedEvent{
				EventID: event.EventID, SessionUUID: event.SessionUUID, Protocol: event.Protocol,
				ExternalSessionID: event.ExternalSessionID, Username: event.Username, Type: event.Type,
				EventTime: event.EventTime, InputBytes: event.InputBytes, OutputBytes: event.OutputBytes,
			}
			if err := spool.Enqueue(mapped); err != nil {
				fatal("durable enqueue failed: " + err.Error())
			}
			result.Enqueued++
		}
		result.Mode = "spool-only"
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fatal("result output failed")
	}
}

func fatal(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}
