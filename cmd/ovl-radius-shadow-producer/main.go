// Command ovl-radius-shadow-producer is an offline JSONL converter. It has no
// FreeRADIUS hook, socket, spool, network, timer, service or database access.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"ovl-rebuilt-api/internal/accounting"
	radius "ovl-rebuilt-api/internal/adapters/radius"
	"ovl-rebuilt-api/internal/nodeagent"
)

const (
	maxInputLine = 64 * 1024
	maxRecords   = 10000
)

type sourceRecord struct {
	Protocol        string  `json:"protocol"`
	NASIdentifier   string  `json:"nas_identifier"`
	NASIP           string  `json:"nas_ip"`
	SessionID       string  `json:"acct_session_id"`
	SourceEventID   string  `json:"source_event_id,omitempty"`
	Username        string  `json:"username"`
	Status          string  `json:"acct_status_type"`
	InputOctets     *uint32 `json:"input_octets"`
	OutputOctets    *uint32 `json:"output_octets"`
	InputGigawords  *uint32 `json:"input_gigawords"`
	OutputGigawords *uint32 `json:"output_gigawords"`
	EventTime       int64   `json:"event_timestamp"`
}

func counterValue(v *uint32) uint32 {
	if v == nil {
		return 0
	}
	return *v
}

func (r sourceRecord) validateCounters() error {
	return radius.ValidateSourceCounters(r.record(), r.InputOctets != nil, r.OutputOctets != nil, r.InputGigawords != nil, r.OutputGigawords != nil)
}

func (r sourceRecord) record() radius.Record {
	return radius.Record{
		Protocol:  accounting.Protocol(strings.ToLower(strings.TrimSpace(r.Protocol))),
		SessionID: r.SessionID, SourceEventID: r.SourceEventID,
		Username: r.Username, Status: r.Status,
		InputOctets: counterValue(r.InputOctets), OutputOctets: counterValue(r.OutputOctets),
		InputGigawords: counterValue(r.InputGigawords), OutputGigawords: counterValue(r.OutputGigawords),
		EventTime: r.EventTime,
	}
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("ovl-radius-shadow-producer", flag.ContinueOnError)
	fs.SetOutput(stderr)
	registryPath := fs.String("registry", "", "trusted OpenGate source identity registry JSON (required)")
	inputPath := fs.String("input", "", "JSONL input file (required; no live RADIUS input)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || strings.TrimSpace(*registryPath) == "" || strings.TrimSpace(*inputPath) == "" {
		return errors.New("-registry and -input are required; positional arguments are not accepted")
	}
	registryData, err := os.ReadFile(*registryPath)
	if err != nil {
		return fmt.Errorf("read source registry: %w", err)
	}
	registry, err := radius.LoadSourceRegistry(registryData)
	if err != nil {
		return fmt.Errorf("load source registry: %w", err)
	}

	file, err := os.Open(*inputPath)
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer file.Close()

	events, err := readAndMapRegistry(file, registry)
	if err != nil {
		return err
	}
	// Output is written only after the complete input has passed validation,
	// preventing a malformed later line from producing a partial event batch.
	writer := bufio.NewWriter(stdout)
	encoder := json.NewEncoder(writer)
	for _, event := range events {
		if err := encoder.Encode(event); err != nil {
			return fmt.Errorf("encode output event: %w", err)
		}
	}
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("flush output: %w", err)
	}
	return nil
}

func readAndMapRegistry(input io.Reader, registry *radius.SourceRegistry) ([]nodeagent.UnifiedEvent, error) {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), maxInputLine)
	events := make([]nodeagent.UnifiedEvent, 0)
	for line := 1; scanner.Scan(); line++ {
		if len(events) >= maxRecords {
			return nil, fmt.Errorf("input exceeds %d records", maxRecords)
		}
		data := bytes.TrimSpace(scanner.Bytes())
		if len(data) == 0 {
			return nil, fmt.Errorf("line %d: blank records are not allowed", line)
		}
		var source sourceRecord
		if err := radius.DecodeStrictSourceObject(data, &source); err != nil {
			return nil, fmt.Errorf("line %d: invalid JSON record: %w", line, err)
		}
		if err := source.validateCounters(); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		protocol := accounting.Protocol(strings.ToLower(strings.TrimSpace(source.Protocol)))
		binding, err := registry.Resolve(protocol, source.NASIdentifier, source.NASIP)
		if err != nil {
			return nil, fmt.Errorf("line %d: source identity rejected: %w", line, err)
		}
		record := source.record()
		record.EndpointUUID = binding.EndpointUUID
		event, err := radius.ToUnifiedEvent(binding.NodeUUID, record)
		if err != nil {
			return nil, fmt.Errorf("line %d: RADIUS record rejected: %w", line, err)
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read JSONL input: %w", err)
	}
	if len(events) == 0 {
		return nil, errors.New("input contains no RADIUS records")
	}
	return events, nil
}

func readAndMap(input io.Reader, nodeUUID, expectedNAS string, expectedProtocol accounting.Protocol) ([]nodeagent.UnifiedEvent, error) {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), maxInputLine)
	events := make([]nodeagent.UnifiedEvent, 0)
	for line := 1; scanner.Scan(); line++ {
		if len(events) >= maxRecords {
			return nil, fmt.Errorf("input exceeds %d records", maxRecords)
		}
		data := bytes.TrimSpace(scanner.Bytes())
		if len(data) == 0 {
			return nil, fmt.Errorf("line %d: blank records are not allowed", line)
		}
		var source sourceRecord
		if err := radius.DecodeStrictSourceObject(data, &source); err != nil {
			return nil, fmt.Errorf("line %d: invalid JSON record: %w", line, err)
		}
		if err := source.validateCounters(); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if (expectedNAS != "" && source.NASIdentifier != expectedNAS) || (expectedProtocol != "" && strings.ToLower(strings.TrimSpace(source.Protocol)) != string(expectedProtocol)) {
			return nil, fmt.Errorf("line %d: NAS-Identifier or protocol does not match the explicitly selected source", line)
		}
		event, err := radius.ToUnifiedEvent(nodeUUID, source.record())
		if err != nil {
			return nil, fmt.Errorf("line %d: RADIUS record rejected: %w", line, err)
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read JSONL input: %w", err)
	}
	if len(events) == 0 {
		return nil, errors.New("input contains no RADIUS records")
	}
	return events, nil
}
