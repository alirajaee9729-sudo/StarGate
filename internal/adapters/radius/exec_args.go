package radius

import (
	"fmt"
	"strconv"
	"strings"

	"ovl-rebuilt-api/internal/accounting"
)

// DecodeFreeRADIUSExecArgs decodes the positional arguments currently passed
// by the audited OpenGate FreeRADIUS exec modules. args excludes argv[0].
// It is a pure parser: it performs no I/O and never fills missing source data.
func DecodeFreeRADIUSExecArgs(protocol accounting.Protocol, args []string) (Record, string, string, error) {
	if len(args) != 13 {
		return Record{}, "", "", fmt.Errorf("%s exec argument count: got %d, want 13", protocol, len(args))
	}
	if protocol != accounting.Cisco && protocol != accounting.L2TP && protocol != accounting.IKEv2 {
		return Record{}, "", "", fmt.Errorf("unsupported RADIUS exec protocol %q", protocol)
	}

	statusToken := strings.ToLower(strings.TrimSpace(args[0]))
	status := map[string]string{
		"1": "Start", "start": "Start",
		"2": "Stop", "stop": "Stop",
		"3": "Interim-Update", "interim-update": "Interim-Update", "interimupdate": "Interim-Update",
	}[statusToken]
	if status == "" {
		return Record{}, "", "", fmt.Errorf("unsupported Acct-Status-Type %q", args[0])
	}

	// OCserv has no NAS-Port argument and includes Calling-Station-Id at
	// position 12. L2TP/IKEv2 include NAS-Port at position 4 instead.
	var nasIP, nasIdentifier string
	var inputOctets, outputOctets, inputGigawords, outputGigawords, eventTime string
	if protocol == accounting.Cisco {
		nasIP, inputOctets, outputOctets = args[3], args[5], args[6]
		inputGigawords, outputGigawords, eventTime = args[7], args[8], args[10]
		nasIdentifier = args[12]
	} else {
		nasIP, inputOctets, outputOctets = args[3], args[6], args[7]
		inputGigawords, outputGigawords, eventTime = args[8], args[9], args[11]
		nasIdentifier = args[12]
	}

	parseCounter := func(name, value string) (uint32, error) {
		value = strings.TrimSpace(value)
		// Preserve the zero value temporarily; presence is checked below.
		if value == "" {
			return 0, nil
		}
		n, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return 0, fmt.Errorf("invalid %s: %w", name, err)
		}
		return uint32(n), nil
	}
	inOct, err := parseCounter("Acct-Input-Octets", inputOctets)
	if err != nil {
		return Record{}, "", "", err
	}
	outOct, err := parseCounter("Acct-Output-Octets", outputOctets)
	if err != nil {
		return Record{}, "", "", err
	}
	inGW, err := parseCounter("Acct-Input-Gigawords", inputGigawords)
	if err != nil {
		return Record{}, "", "", err
	}
	outGW, err := parseCounter("Acct-Output-Gigawords", outputGigawords)
	if err != nil {
		return Record{}, "", "", err
	}
	timestamp, err := strconv.ParseInt(strings.TrimSpace(eventTime), 10, 64)
	if err != nil || timestamp < 1 {
		return Record{}, "", "", fmt.Errorf("invalid source Event-Timestamp")
	}
	if strings.TrimSpace(args[1]) == "" || strings.TrimSpace(args[2]) == "" || strings.TrimSpace(nasIP) == "" || strings.TrimSpace(nasIdentifier) == "" {
		return Record{}, "", "", fmt.Errorf("missing required username, Acct-Session-Id, NAS-IP-Address or NAS-Identifier")
	}

	record := Record{
		Protocol: protocol, SessionID: args[2], Username: args[1], Status: status,
		InputOctets: inOct, OutputOctets: outOct,
		InputGigawords: inGW, OutputGigawords: outGW, EventTime: timestamp,
	}
	if err := ValidateSourceCounters(record, strings.TrimSpace(inputOctets) != "", strings.TrimSpace(outputOctets) != "", strings.TrimSpace(inputGigawords) != "", strings.TrimSpace(outputGigawords) != ""); err != nil {
		return Record{}, "", "", err
	}
	return record, strings.TrimSpace(nasIdentifier), strings.TrimSpace(nasIP), nil
}
