package openvpn

import (
	"strings"
	"testing"
)

const statusV3Fixture = "TITLE\tOpenVPN 2.6.19\n" +
	"TIME\tSun Dec 27 04:24:20 2026\t1798345460\n" +
	"HEADER\tCLIENT_LIST\tCommon Name\tReal Address\tVirtual Address\tVirtual IPv6 Address\tBytes Received\tBytes Sent\tConnected Since\tConnected Since (time_t)\tUsername\tClient ID\tPeer ID\tData Channel Cipher\n" +
	"CLIENT_LIST\tduplicate-user\t198.51.100.10:54321\t10.1.0.10\tfd42::10\t1024\t2048\tSun Dec 27 04:20:00 2026\t1798345200\tduplicate-user\t41\t17\tAES-256-GCM\n" +
	"CLIENT_LIST\tduplicate-user\t198.51.100.11:54322\t10.1.0.11\tfd42::11\t4096\t8192\tSun Dec 27 04:21:00 2026\t1798345260\tduplicate-user\t42\t18\tAES-256-GCM\n" +
	"HEADER\tROUTING_TABLE\tVirtual Address\tCommon Name\tReal Address\tLast Ref\n" +
	"END\n"

func TestParseStatusV3SupportsDuplicateCommonNames(t *testing.T) {
	s, err := ParseStatusV3(strings.NewReader(statusV3Fixture))
	if err != nil {
		t.Fatal(err)
	}
	if s.ServerTime != 1798345460 || len(s.Clients) != 2 {
		t.Fatalf("unexpected snapshot: %+v", s)
	}
	if s.Clients[0].CommonName != s.Clients[1].CommonName {
		t.Fatal("fixture must model duplicate-cn")
	}
	if s.Clients[0].ClientID == s.Clients[1].ClientID || s.Clients[0].PeerID == s.Clients[1].PeerID {
		t.Fatal("OpenVPN per-client IDs were not parsed distinctly")
	}
}

func TestParseStatusV3RejectsV1AndMissingIdentityColumns(t *testing.T) {
	if _, err := ParseStatusV3(strings.NewReader("TITLE,OpenVPN\nEND\n")); err == nil {
		t.Fatal("status v1 accepted")
	}
	bad := strings.Replace(statusV3Fixture, "\tClient ID", "\tNo Client ID", 1)
	if _, err := ParseStatusV3(strings.NewReader(bad)); err == nil {
		t.Fatal("status without Client ID accepted")
	}
}

func TestStatusClientIdentitySeparatesDuplicateCNAndDaemonRestart(t *testing.T) {
	s, err := ParseStatusV3(strings.NewReader(statusV3Fixture))
	if err != nil {
		t.Fatal(err)
	}
	a, err := StatusClientIdentity(openVPNTestNode, "123e4567-e89b-42d3-a456-426614174001:10001", s.Clients[0])
	if err != nil {
		t.Fatal(err)
	}
	b, err := StatusClientIdentity(openVPNTestNode, "123e4567-e89b-42d3-a456-426614174001:10001", s.Clients[1])
	if err != nil {
		t.Fatal(err)
	}
	restarted, err := StatusClientIdentity(openVPNTestNode, "123e4567-e89b-42d3-a456-426614174001:20002", s.Clients[0])
	if err != nil {
		t.Fatal(err)
	}
	if a.SessionUUID == b.SessionUUID || a.SessionUUID == restarted.SessionUUID {
		t.Fatal("connection generation identity collision")
	}
	retry, err := StatusClientIdentity(openVPNTestNode, "123e4567-e89b-42d3-a456-426614174001:10001", s.Clients[0])
	if err != nil {
		t.Fatal(err)
	}
	if a.SessionUUID != retry.SessionUUID {
		t.Fatal("status retry changed session identity")
	}
}

func TestStatusClientEventIDIsRetryStable(t *testing.T) {
	a, err := StatusClientEventID("openvpn:session-1", "interim", 100, 200)
	if err != nil {
		t.Fatal(err)
	}
	b, err := StatusClientEventID("openvpn:session-1", "interim", 100, 200)
	if err != nil {
		t.Fatal(err)
	}
	c, err := StatusClientEventID("openvpn:session-1", "interim", 101, 200)
	if err != nil {
		t.Fatal(err)
	}
	if a != b || a == c {
		t.Fatal("event identity is not stable and counter-sensitive")
	}
}

func TestStatusV3RequiresIdentityColumnsEvenWhenNoClients(t *testing.T) {
	withoutIDs := strings.Replace(statusV3Fixture, "\tClient ID\tPeer ID", "\tIgnored Client\tIgnored Peer", 1)
	withoutIDs = strings.Replace(withoutIDs, "\t41\t17", "\t41\t17", 1)
	withoutIDs = strings.Replace(withoutIDs, "CLIENT_LIST\tduplicate-user\t198.51.100.10:54321\t10.1.0.10\tfd42::10\t1024\t2048\tSun Dec 27 04:20:00 2026\t1798345200\tduplicate-user\t41\t17\tAES-256-GCM\n", "", 1)
	withoutIDs = strings.Replace(withoutIDs, "CLIENT_LIST\tduplicate-user\t198.51.100.11:54322\t10.1.0.11\tfd42::11\t4096\t8192\tSun Dec 27 04:21:00 2026\t1798345260\tduplicate-user\t42\t18\tAES-256-GCM\n", "", 1)
	if _, err := ParseStatusV3(strings.NewReader(withoutIDs)); err == nil {
		t.Fatal("empty snapshot without client identity columns accepted")
	}
}

func TestStatusClientIdentityAllowsZeroClientAndPeerIDs(t *testing.T) {
	c := StatusClient{ClientID: 0, PeerID: 0, HasClientID: true, HasPeerID: true, ConnectedSinceAt: 1798345200}
	if _, err := StatusClientIdentity(openVPNTestNode, "123e4567-e89b-42d3-a456-426614174001:10001", c); err != nil {
		t.Fatalf("valid zero-valued IDs rejected: %v", err)
	}
}

func TestStatusClientIdentitySeparatesReconnectWithReusedOpenVPNIDs(t *testing.T) {
	c := StatusClient{ClientID: 41, PeerID: 17, HasClientID: true, HasPeerID: true, ConnectedSinceAt: 1798345200}
	first, err := StatusClientIdentity(openVPNTestNode, "123e4567-e89b-42d3-a456-426614174001:10001", c)
	if err != nil {
		t.Fatal(err)
	}
	c.ConnectedSinceAt++
	reconnected, err := StatusClientIdentity(openVPNTestNode, "123e4567-e89b-42d3-a456-426614174001:10001", c)
	if err != nil {
		t.Fatal(err)
	}
	if first.SessionUUID == reconnected.SessionUUID {
		t.Fatal("reconnect with reused Client ID/Peer ID shared the previous generation")
	}
}

func TestStatusClientIdentityRejectsMalformedDaemonEpoch(t *testing.T) {
	c := StatusClient{ClientID: 1, PeerID: 1, HasClientID: true, HasPeerID: true, ConnectedSinceAt: 1798345200}
	for _, epoch := range []string{"", "boot-uuid:100", "123e4567-e89b-42d3-a456-426614174001:0", "123e4567-e89b-42d3-a456-426614174001:010", "123E4567-E89B-42D3-A456-426614174001:10", "123e4567-e89b-42d3-a456-426614174001:10:extra"} {
		if _, err := StatusClientIdentity(openVPNTestNode, epoch, c); err == nil {
			t.Fatalf("malformed daemon epoch accepted: %q", epoch)
		}
	}
}

func TestParseStatusV3RejectsDuplicateClientPeerIdentity(t *testing.T) {
	duplicate := strings.Replace(statusV3Fixture,
		"198.51.100.11:54322\t10.1.0.11\tfd42::11\t4096\t8192\tSun Dec 27 04:21:00 2026\t1798345260\tduplicate-user\t42\t18",
		"198.51.100.11:54322\t10.1.0.11\tfd42::11\t4096\t8192\tSun Dec 27 04:21:00 2026\t1798345260\tduplicate-user\t41\t17", 1)
	if _, err := ParseStatusV3(strings.NewReader(duplicate)); err == nil {
		t.Fatal("duplicate Client ID/Peer ID pair accepted")
	}
}

func TestParseStatusV3RejectsDuplicateHeaderNames(t *testing.T) {
	duplicate := strings.Replace(statusV3Fixture, "\tPeer ID\tData Channel Cipher", "\tClient ID\tData Channel Cipher", 1)
	if _, err := ParseStatusV3(strings.NewReader(duplicate)); err == nil {
		t.Fatal("duplicate status header accepted")
	}
}
