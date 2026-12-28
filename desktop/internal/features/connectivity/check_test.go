package connectivity

import "testing"

func TestParseExitReadsAddressAndOperator(t *testing.T) {
	address, operator := parseExit([]byte(`{"ip":"2001:db8::2","asn":64512,"asn_organization":" Example "}`))
	if address != "2001:db8::2" || operator != "AS64512 · Example" {
		t.Fatalf("got %q %q", address, operator)
	}
}

func TestParseExitRejectsInvalidAddress(t *testing.T) {
	if address, operator := parseExit([]byte(`{"ip":"not-an-ip","asn":1,"asn_organization":"Example"}`)); address != "" || operator != "" {
		t.Fatalf("got %q %q", address, operator)
	}
}
