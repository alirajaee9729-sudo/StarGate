package statusdb

import (
	"context"
	"errors"
	"testing"
)

type fakeSetMutator struct {
	operation string
	key       string
	member    interface{}
}

func (f *fakeSetMutator) SAdd(_ context.Context, key string, members ...interface{}) error {
	f.operation, f.key, f.member = "SAdd", key, members[0]
	return nil
}
func (f *fakeSetMutator) SRem(_ context.Context, key string, members ...interface{}) error {
	f.operation, f.key, f.member = "SRem", key, members[0]
	return nil
}

func TestAddOnlineMemberUsesRecoveredKeyAndSAdd(t *testing.T) {
	fake := &fakeSetMutator{}
	if err := AddOnlineMember(context.Background(), fake, "profile-x", "legacy-member"); err != nil {
		t.Fatal(err)
	}
	if fake.operation != "SAdd" || fake.key != "on-id:profile-x" || fake.member != "legacy-member" {
		t.Fatalf("unexpected Redis mutation: %#v", fake)
	}
}

func TestRemoveOnlineMemberUsesRecoveredKeyAndSRem(t *testing.T) {
	fake := &fakeSetMutator{}
	if err := RemoveOnlineMember(context.Background(), fake, "profile-x", "legacy-member"); err != nil {
		t.Fatal(err)
	}
	if fake.operation != "SRem" || fake.key != "on-id:profile-x" || fake.member != "legacy-member" {
		t.Fatalf("unexpected Redis mutation: %#v", fake)
	}
}

func TestOnlineMemberRejectsEmptyMember(t *testing.T) {
	fake := &fakeSetMutator{}
	if err := AddOnlineMember(context.Background(), fake, "profile-x", ""); !errors.Is(err, ErrEmptyOnlineMember) {
		t.Fatalf("expected empty member error, got %v", err)
	}
	if fake.operation != "" {
		t.Fatal("Redis must not be called for an empty member")
	}
}

func TestComposeOnlineMember(t *testing.T) {
	got := ComposeOnlineMember("cust-7", "alice", "10.0.0.7", "ger1")
	want := "cust-7alice:10.0.0.7ger1"
	if got != want {
		t.Fatalf("ComposeOnlineMember() = %q, want %q", got, want)
	}
}
