// Package protocol contains wire-level names recovered from the deployed Go binaries.
package protocol

import "errors"

const (
	AuthPath = "ovs_auth_user_pass"

	OperationUpClient       = "up_client"
	OperationDownClient     = "down_client"
	OperationUpClientRadius = "up_client_radius"
)

var ErrUnknownOperation = errors.New("unknown status operation")

// ParseStatusOperation accepts only the three operation names dispatched by
// the currently deployed status_api binary.
func ParseStatusOperation(value string) (string, error) {
	switch value {
	case OperationUpClient, OperationDownClient, OperationUpClientRadius:
		return value, nil
	default:
		return "", ErrUnknownOperation
	}
}
