package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"ovl-rebuilt-api/internal/shadowstate"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"ovl-rebuilt-api/internal/adapters/openvpn"
)

var nodeSlugPattern = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,62}$")

type summary struct {
	Enqueued        int    `json:"enqueued,omitempty"`
	Mode            string `json:"mode"`
	Protocol        string `json:"protocol"`
	NodeUUID        string `json:"node_uuid"`
	SnapshotTime    int64  `json:"snapshot_time"`
	ObservedClients int    `json:"observed_clients"`
	MappedInterim   int    `json:"mapped_interim"`
	Delivery        bool   `json:"delivery"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Lifecycle processing requires explicit local state and policy.
func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("ovl-openvpn-shadow-producer", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("state-dir", "", "optional private directory per daemon for spool-only lifecycle processing")
	missed := fs.Int("missed-before-stop", 0, "required with state-dir (1..10)")
	gap := fs.Int64("max-gap-seconds", 0, "required with state-dir (1..3600)")
	nodeUUID := fs.String("node-uuid", "", "immutable enrolled node UUID (required)")
	nodeSlug := fs.String("node-slug", "", "canonical node slug (required)")
	statusFile := fs.String("status-file", "/var/log/openvpn/status.log", "OpenVPN status-version 3 file")
	procRoot := fs.String("proc-root", "/proc", "Linux procfs root")
	pid := fs.Int("pid", 0, "OpenVPN daemon PID (required)")
	attempts := fs.Int("attempts", 10, "bounded status read attempts (1..10; default observation window is 9s)")
	retryDelay := fs.Duration("retry-delay", time.Second, "delay between status read attempts (0..1s; default observation window is 9s)")
	maxClients := fs.Int("max-clients", 10000, "maximum clients accepted from one snapshot (1..10000)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if strings.TrimSpace(*nodeUUID) == "" || !nodeSlugPattern.MatchString(*nodeSlug) ||
		*pid <= 0 || strings.TrimSpace(*statusFile) == "" || strings.TrimSpace(*procRoot) == "" {
		return errors.New("node-uuid, valid node-slug, positive pid, status-file and proc-root are required")
	}
	if *attempts < 1 || *attempts > 10 || *retryDelay < 0 || *retryDelay > time.Second ||
		*maxClients < 1 || *maxClients > 10000 {
		return errors.New("attempts, retry-delay or max-clients is outside its safe bound")
	}

	if (*dir == "" && (*missed != 0 || *gap != 0)) || (*dir != "" && (*missed < 1 || *missed > 10 || *gap < 1 || *gap > 3600)) {
		return errors.New("invalid lifecycle policy")
	}
	epochBefore, err := openvpn.ReadOpenVPNDaemonEpoch(*procRoot, *pid)
	if err != nil {
		return fmt.Errorf("OpenVPN daemon identity unavailable: %w", err)
	}
	snapshot, err := openvpn.ReadStatusV3File(*statusFile, *attempts, *retryDelay)
	if err != nil {
		return fmt.Errorf("complete status-v3 snapshot unavailable: %w", err)
	}
	epochAfter, err := openvpn.ReadOpenVPNDaemonEpoch(*procRoot, *pid)
	if err != nil || epochAfter != epochBefore {
		return errors.New("OpenVPN daemon changed during snapshot observation")
	}
	if len(snapshot.Clients) > *maxClients {
		return errors.New("status snapshot exceeds configured client limit")
	}
	events, err := openvpn.BuildStatusObservationBatch(*nodeUUID, *nodeSlug, epochBefore, snapshot)
	if err != nil {
		return fmt.Errorf("OpenVPN shadow batch rejected: %w", err)
	}

	result := summary{
		Mode: "dry-run", Protocol: "openvpn", NodeUUID: *nodeUUID,
		SnapshotTime: snapshot.ServerTime, ObservedClients: len(snapshot.Clients),
		MappedInterim: len(events), Delivery: false,
	}
	if *dir != "" {
		spool, err := shadowstate.Spool(*dir)
		if err != nil {
			return err
		}
		store, err := openvpn.NewLifecycleStore(filepath.Join(*dir, "checkpoint.json"), spool)
		if err != nil {
			return err
		}
		batch, err := store.Process(*nodeUUID, *nodeSlug, epochBefore, snapshot, openvpn.LifecyclePolicy{MissedSnapshotsBeforeStop: uint32(*missed), MaxSnapshotGapSeconds: *gap})
		if err != nil {
			return err
		}
		result.Mode = "spool-only"
		result.MappedInterim = 0
		result.Enqueued = len(batch)
		for _, event := range batch {
			if event.Type == "interim" {
				result.MappedInterim++
			}
		}
	}
	if err := json.NewEncoder(stdout).Encode(result); err != nil {
		return fmt.Errorf("write summary: %w", err)
	}
	return nil
}
