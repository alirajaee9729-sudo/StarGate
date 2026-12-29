package radius

import (
	"errors"
	"strings"
)

var ErrIncompleteCounters = errors.New("incomplete RADIUS cumulative counters")

// ValidateSourceCounters is an observation-only source boundary policy.
// Zero/absent Start counters can establish a zero baseline. Any nonzero Start,
// Interim or Stop must carry all four words; no implicit high-word reset.
func ValidateSourceCounters(r Record, input, output, inputHigh, outputHigh bool) error {
	if input && output && inputHigh && outputHigh {
		return nil
	}
	if strings.EqualFold(strings.TrimSpace(r.Status), "start") &&
		r.InputOctets == 0 && r.OutputOctets == 0 && r.InputGigawords == 0 && r.OutputGigawords == 0 {
		return nil
	}
	return ErrIncompleteCounters
}
