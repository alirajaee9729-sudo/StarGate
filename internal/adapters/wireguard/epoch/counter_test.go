package epoch

import (
	"errors"
	"path/filepath"
	"testing"
)

const event1 = "123e4567-e89b-42d3-a456-426614174101"
const event2 = "123e4567-e89b-42d3-a456-426614174102"
const event3 = "123e4567-e89b-42d3-a456-426614174103"
const epoch1 = "123e4567-e89b-42d3-a456-426614174201"
const iface = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
const peer = "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"

func TestEpochCountersAreMonotonicAndOutboxIsDurable(t *testing.T) {
	j,err:=Open(filepath.Join(t.TempDir(),"journal.sqlite"),nodeID,serverID);if err!=nil{t.Fatal(err)};defer j.Close()
	if err:=j.StartEpoch(StartRequest{EventID:event1,EpochUUID:epoch1,InterfaceIdentity:iface,PublicKeyHash:peer,RXBytes:100,TXBytes:200,Evidence:ConfirmedPeerAdd,Payload:[]byte("start")});err!=nil{t.Fatal(err)}
	got,err:=j.ApplyInterim(event2,epoch1,150,260,[]byte("interim-1"));if err!=nil{t.Fatal(err)}
	if got.DeltaRX!=50 || got.DeltaTX!=60 || got.Duplicate || got.Quarantined{t.Fatalf("unexpected interim result: %+v",got)}
	dup,err:=j.ApplyInterim(event2,epoch1,150,260,[]byte("interim-1"));if err!=nil || !dup.Duplicate{t.Fatalf("identical retry not idempotent: %+v %v",dup,err)}
	if _,err:=j.ApplyInterim(event2,epoch1,151,260,[]byte("different-payload"));!errors.Is(err,ErrEpochConflict){t.Fatalf("conflicting duplicate accepted: %v",err)}
	rows,err:=j.PendingOutbox(10);if err!=nil{t.Fatal(err)}
	if len(rows)!=2 || rows[0].EventID!=event1 || rows[1].EventID!=event2{t.Fatalf("unexpected outbox: %+v",rows)}
	if err:=j.AckOutbox(event1);err!=nil{t.Fatal(err)}
	rows,err=j.PendingOutbox(10);if err!=nil{t.Fatal(err)}
	if len(rows)!=1 || rows[0].EventID!=event2{t.Fatalf("acknowledged event still pending: %+v",rows)}
}

func TestCounterRegressionIsQuarantinedAndStopsEpoch(t *testing.T) {
	j,err:=Open(filepath.Join(t.TempDir(),"journal.sqlite"),nodeID,serverID);if err!=nil{t.Fatal(err)};defer j.Close()
	if err:=j.StartEpoch(StartRequest{EventID:event1,EpochUUID:epoch1,InterfaceIdentity:iface,PublicKeyHash:peer,RXBytes:100,TXBytes:200,Evidence:BaselineOnly,Payload:[]byte("baseline")});err!=nil{t.Fatal(err)}
	got,err:=j.ApplyInterim(event3,epoch1,99,220,[]byte("regressed"));if err!=nil{t.Fatal(err)}
	if !got.Quarantined || got.DeltaRX!=0 || got.DeltaTX!=0{t.Fatalf("regression not quarantined: %+v",got)}
	if _,err:=j.ApplyInterim("123e4567-e89b-42d3-a456-426614174104",epoch1,120,240,[]byte("after-regression"));!errors.Is(err,ErrEpochConflict){t.Fatalf("uncertain epoch accepted more counters: %v",err)}
	var count int
	if err:=j.db.QueryRow(`SELECT COUNT(*) FROM accounting_quarantine WHERE event_id=?`,event3).Scan(&count);err!=nil{t.Fatal(err)}
	if count!=1{t.Fatalf("quarantine row count=%d, want 1",count)}
}

func TestStartEpochCannotReplaceActiveEpoch(t *testing.T) {
	j,err:=Open(filepath.Join(t.TempDir(),"journal.sqlite"),nodeID,serverID);if err!=nil{t.Fatal(err)};defer j.Close()
	req:=StartRequest{EventID:event1,EpochUUID:epoch1,InterfaceIdentity:iface,PublicKeyHash:peer,RXBytes:0,TXBytes:0,Evidence:ConfirmedPeerAdd,Payload:[]byte("start")}
	if err:=j.StartEpoch(req);err!=nil{t.Fatal(err)}
	req.EventID=event2
	req.EpochUUID="123e4567-e89b-42d3-a456-426614174202"
	if err:=j.StartEpoch(req);!errors.Is(err,ErrActiveEpochExists){t.Fatalf("active epoch replaced: %v",err)}
}
