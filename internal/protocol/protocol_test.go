package protocol

import "testing"

func TestRecoveredStatusOperations(t *testing.T) {
	valid := []string{OperationUpClient, OperationDownClient, OperationUpClientRadius}
	for _, op := range valid {
		got, err := ParseStatusOperation(op)
		if err != nil || got != op {
			t.Fatalf("ParseStatusOperation(%q) = %q, %v", op, got, err)
		}
	}
}

func TestUnknownStatusOperationRejected(t *testing.T) {
	for _, op := range []string{"", "up-client", "delete_client", "UP_CLIENT"} {
		if _, err := ParseStatusOperation(op); err != ErrUnknownOperation {
			t.Fatalf("ParseStatusOperation(%q) error = %v", op, err)
		}
	}
}

func TestRecoveredAuthPath(t *testing.T) {
	if len(AuthPath) != 18 || AuthPath != "ovs_auth_user_pass" {
		t.Fatalf("unexpected recovered auth path %q (len %d)", AuthPath, len(AuthPath))
	}
}
