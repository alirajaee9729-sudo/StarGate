package epoch

import (
	"encoding/base64"
	"strings"
	"testing"
)

func testWGKey(b byte) string {
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = b
	}
	return base64.StdEncoding.EncodeToString(raw)
}

func TestParseKernelDumpCanonicalAndSecretFree(t *testing.T) {
	priv, pub := testWGKey(1), testWGKey(2)
	peerA, peerB, psk := testWGKey(3), testWGKey(4), testWGKey(5)
	rowA := peerA + "\t" + psk + "\t192.0.2.10:51820\t10.0.0.2/24,2001:db8::1/64\t123\t900\t700\t25"
	rowB := peerB + "\t(none)\t(none)\t10.0.1.2/32\t0\t0\t0\t0"
	one, err := ParseKernelDump(priv + "\t" + pub + "\t51820\t0x20\n" + rowA + "\n" + rowB)
	if err != nil {
		t.Fatal(err)
	}
	two, err := ParseKernelDump(priv + "\t" + pub + "\t51820\t0x20\n" + rowB + "\n" + rowA)
	if err != nil {
		t.Fatal(err)
	}
	h1, _ := one.SHA256()
	h2, _ := two.SHA256()
	if h1 != h2 {
		t.Fatalf("ordering changed hash: %s != %s", h1, h2)
	}
	encoded, _ := one.CanonicalBytes()
	if strings.Contains(string(encoded), priv) || strings.Contains(string(encoded), psk) {
		t.Fatal("secret leaked")
	}
	if len(one.Peers) != 2 || one.Peers[0].PublicKey != peerA || one.Peers[0].AllowedIPs[0] != "10.0.0.0/24" {
		t.Fatalf("unexpected snapshot: %+v", one)
	}
}
func TestParseKernelDumpRejectsMalformedSnapshot(t *testing.T) {
	priv, pub, peer := testWGKey(1), testWGKey(2), testWGKey(3)
	valid := priv + "\t" + pub + "\t51820\t0\n" + peer + "\t(none)\t(none)\t10.0.0.2/32\t1\t2\t3\t0"
	bad := []string{"", "short\tinterface", strings.Replace(valid, "10.0.0.2/32", "not-a-prefix", 1), strings.Replace(valid, "51820", "70000", 1), strings.Replace(valid, "\t2\t3\t0", "\t-2\t3\t0", 1), strings.Replace(valid, "\t(none)\t(none)", "\tbad-key\t(none)", 1), valid + "\nmalformed-peer-row"}
	for i, dump := range bad {
		if _, err := ParseKernelDump(dump); err == nil {
			t.Errorf("case %d accepted malformed dump", i)
		}
	}
}
func TestParseKernelDumpRejectsDuplicatePeer(t *testing.T) {
	priv, pub, peer := testWGKey(1), testWGKey(2), testWGKey(3)
	row := peer + "\t(none)\t(none)\t10.0.0.2/32\t1\t2\t3\t0"
	if _, err := ParseKernelDump(priv + "\t" + pub + "\t51820\t0\n" + row + "\n" + row); err == nil {
		t.Fatal("duplicate peer accepted")
	}
}
