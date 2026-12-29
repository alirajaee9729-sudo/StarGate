package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"ovl-rebuilt-api/internal/accounting"
	"ovl-rebuilt-api/internal/nodeagent"
)

const maxEventBytes = 64 * 1024

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "keygen":
		keygen(os.Args[2:])
	case "send":
		send(os.Args[2:])
	case "send-unified":
		sendUnified(os.Args[2:])
	case "spool-send-unified":
		spoolSendUnified(os.Args[2:])
	case "drain-unified":
		drainUnified(os.Args[2:])
	case "health-check":
		healthCheck(os.Args[2:])
	case "spool-status":
		spoolStatus(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: ovl-node-agent keygen --private-key /etc/ovl/node.key")
	fmt.Fprintln(os.Stderr, "       ovl-node-agent send --config /etc/ovl-node-agent.json < event.json")
	fmt.Fprintln(os.Stderr, "       ovl-node-agent send-unified --config /etc/ovl-unified-node-agent.json < event.json")
	fmt.Fprintln(os.Stderr, "       ovl-node-agent spool-send-unified --config /etc/ovl-unified-node-agent.json --spool-dir /var/lib/ovl-node-agent/spool < event.json")
	fmt.Fprintln(os.Stderr, "       ovl-node-agent drain-unified --config /etc/ovl-unified-node-agent.json --spool-dir /var/lib/ovl-node-agent/spool")
	fmt.Fprintln(os.Stderr, "       ovl-node-agent health-check --config /etc/ovl-unified-node-agent.json --capabilities wireguard,openvpn")
	fmt.Fprintln(os.Stderr, "       ovl-node-agent spool-status --spool-dir /var/lib/ovl-node-agent/spool")
}

func keygen(args []string) {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	privatePath := fs.String("private-key", "", "private key destination (created mode 0600; never overwritten)")
	_ = fs.Parse(args)
	if *privatePath == "" {
		fmt.Fprintln(os.Stderr, "private-key path is required")
		os.Exit(2)
	}
	publicKey, err := nodeagent.GenerateKeyFile(*privatePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "key generation failed:", err)
		os.Exit(1)
	}
	fmt.Println(publicKey)
}

func send(args []string) {
	fs := flag.NewFlagSet("send", flag.ExitOnError)
	configPath := fs.String("config", "", "node agent JSON config")
	_ = fs.Parse(args)
	if *configPath == "" {
		fmt.Fprintln(os.Stderr, "config path is required")
		os.Exit(2)
	}
	cfg, err := nodeagent.LoadConfig(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "configuration invalid")
		os.Exit(1)
	}
	data, err := io.ReadAll(io.LimitReader(os.Stdin, maxEventBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxEventBytes {
		fmt.Fprintln(os.Stderr, "event input invalid")
		os.Exit(1)
	}
	var event accounting.Event
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&event); err != nil {
		fmt.Fprintln(os.Stderr, "event JSON invalid")
		os.Exit(1)
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		fmt.Fprintln(os.Stderr, "event JSON has trailing data")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	result, err := nodeagent.Send(ctx, cfg, event)
	if err != nil {
		fmt.Fprintln(os.Stderr, "event delivery failed:", err)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, "response output failed")
		os.Exit(1)
	}
}

func drainUnified(args []string) {
	fs := flag.NewFlagSet("drain-unified", flag.ExitOnError)
	configPath := fs.String("config", "", "unified node agent JSON config")
	spoolDir := fs.String("spool-dir", "", "durable event spool directory")
	_ = fs.Parse(args)
	if *configPath == "" || *spoolDir == "" {
		fmt.Fprintln(os.Stderr, "config and spool-dir are required")
		os.Exit(2)
	}
	cfg, err := nodeagent.LoadUnifiedConfig(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "unified configuration invalid")
		os.Exit(1)
	}
	spool, err := nodeagent.NewUnifiedSpool(*spoolDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "spool initialization failed:", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	acked, err := nodeagent.DrainUnified(ctx, cfg, spool)
	if err != nil {
		fmt.Fprintf(os.Stderr, "delivery deferred after %d acknowledgement(s): %v\n", acked, err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stdout, "{\"ok\":true,\"acknowledged\":%d}\n", acked)
}

func spoolSendUnified(args []string) {
	fs := flag.NewFlagSet("spool-send-unified", flag.ExitOnError)
	configPath := fs.String("config", "", "unified node agent JSON config")
	spoolDir := fs.String("spool-dir", "", "durable event spool directory")
	_ = fs.Parse(args)
	if *configPath == "" || *spoolDir == "" {
		fmt.Fprintln(os.Stderr, "config and spool-dir are required")
		os.Exit(2)
	}
	cfg, err := nodeagent.LoadUnifiedConfig(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "unified configuration invalid")
		os.Exit(1)
	}
	data, err := io.ReadAll(io.LimitReader(os.Stdin, maxEventBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxEventBytes {
		fmt.Fprintln(os.Stderr, "event input invalid")
		os.Exit(1)
	}
	var event nodeagent.UnifiedEvent
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&event); err != nil {
		fmt.Fprintln(os.Stderr, "unified event JSON invalid")
		os.Exit(1)
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		fmt.Fprintln(os.Stderr, "event JSON has trailing data")
		os.Exit(1)
	}
	spool, err := nodeagent.NewUnifiedSpool(*spoolDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "spool initialization failed:", err)
		os.Exit(1)
	}
	if err := spool.Enqueue(event); err != nil {
		fmt.Fprintln(os.Stderr, "event persistence failed:", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	acked, err := nodeagent.DrainUnified(ctx, cfg, spool)
	if err != nil {
		fmt.Fprintf(os.Stderr, "event persisted; delivery deferred after %d acknowledgement(s): %v\n", acked, err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stdout, "{\"ok\":true,\"acknowledged\":%d}\n", acked)
}

func sendUnified(args []string) {
	fs := flag.NewFlagSet("send-unified", flag.ExitOnError)
	configPath := fs.String("config", "", "unified node agent JSON config")
	_ = fs.Parse(args)
	if *configPath == "" {
		fmt.Fprintln(os.Stderr, "config path is required")
		os.Exit(2)
	}
	cfg, err := nodeagent.LoadUnifiedConfig(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "unified configuration invalid")
		os.Exit(1)
	}
	data, err := io.ReadAll(io.LimitReader(os.Stdin, maxEventBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxEventBytes {
		fmt.Fprintln(os.Stderr, "event input invalid")
		os.Exit(1)
	}
	var event nodeagent.UnifiedEvent
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&event); err != nil {
		fmt.Fprintln(os.Stderr, "unified event JSON invalid")
		os.Exit(1)
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		fmt.Fprintln(os.Stderr, "event JSON has trailing data")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	result, err := nodeagent.SendUnified(ctx, cfg, event)
	if err != nil {
		fmt.Fprintln(os.Stderr, "unified event delivery failed:", err)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, "response output failed")
		os.Exit(1)
	}
}

func spoolStatus(args []string) {
	fs := flag.NewFlagSet("spool-status", flag.ExitOnError)
	spoolDir := fs.String("spool-dir", "", "durable event spool directory")
	_ = fs.Parse(args)
	if *spoolDir == "" {
		fmt.Fprintln(os.Stderr, "spool-dir is required")
		os.Exit(2)
	}
	spool, err := nodeagent.NewUnifiedSpool(*spoolDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "spool status unavailable")
		os.Exit(1)
	}
	status, err := spool.Status(time.Now())
	if err != nil {
		fmt.Fprintln(os.Stderr, "spool status unavailable")
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(status); err != nil {
		fmt.Fprintln(os.Stderr, "spool status output failed")
		os.Exit(1)
	}
	if status.NearCapacity {
		os.Exit(3)
	}
}

func healthCheck(args []string) {
	fs := flag.NewFlagSet("health-check", flag.ExitOnError)
	configPath := fs.String("config", "", "unified node agent JSON config")
	capabilityList := fs.String("capabilities", "openvpn,wireguard,ocserv,l2tp,ikev2", "comma-separated supported protocol capabilities")
	_ = fs.Parse(args)
	if *configPath == "" {
		fmt.Fprintln(os.Stderr, "config path is required")
		os.Exit(2)
	}
	cfg, err := nodeagent.LoadUnifiedConfig(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "unified configuration invalid")
		os.Exit(1)
	}
	var capabilities []string
	for _, value := range bytes.Split([]byte(*capabilityList), []byte(",")) {
		if v := string(bytes.TrimSpace(value)); v != "" {
			capabilities = append(capabilities, v)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result, err := nodeagent.CheckHealth(ctx, cfg, capabilities)
	if err != nil {
		fmt.Fprintln(os.Stderr, "health challenge failed:", err)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, "health response output failed")
		os.Exit(1)
	}
}
