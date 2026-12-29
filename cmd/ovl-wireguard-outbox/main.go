// One-shot transfer from a dedicated shadow journal. Never calls a kernel backend.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"ovl-rebuilt-api/internal/adapters/wireguard/epoch"
	"ovl-rebuilt-api/internal/shadowstate"
	"path/filepath"
)

func transfer(dir, node, server string, limit int) (int, error) {
	if err := shadowstate.Check(dir); err != nil {
		return 0, err
	}
	path := filepath.Join(dir, "journal.sqlite")
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 || st.Size() == 0 || limit < 1 || limit > 1000 {
		return 0, errors.New("invalid shadow journal or limit")
	}
	lock, err := epoch.AcquireWriterLock(dir)
	if err != nil {
		return 0, err
	}
	defer lock.Close()
	journal, err := epoch.OpenExistingOutbox(path, node, server)
	if err != nil {
		return 0, err
	}
	defer journal.Close()
	spool, err := shadowstate.Spool(dir)
	if err != nil {
		return 0, err
	}
	return epoch.TransferOutboxToSpool(context.Background(), journal, spool, limit)
}

func main() {
	dir := flag.String("state-dir", "", "private shadow directory with journal.sqlite")
	node := flag.String("node-uuid", "", "expected node identity")
	server := flag.String("server-uuid", "", "expected server identity")
	limit := flag.Int("limit", 100, "maximum events (1..1000)")
	flag.Parse()
	if flag.NArg() != 0 {
		os.Exit(2)
	}
	n, err := transfer(*dir, *node, *server, *limit)
	if err != nil {
		fmt.Fprintln(os.Stderr, "shadow transfer failed after", n, "events:", err)
		os.Exit(1)
	}
	fmt.Printf("{\"enqueued\":%d,\"delivery\":false}\n", n)
}
