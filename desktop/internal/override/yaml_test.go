// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package override

import (
	"bytes"
	"reflect"
	"testing"
)

func TestApplyAndroidYAML(t *testing.T) {
	source := []byte(`dns:
  enable: true
  nameserver: [system]
  nameserver-policy: {old.example: system}
rules: [DOMAIN, MATCH]
proxy-groups:
  - {name: Group, type: url-test}
  - {name: Keep, type: select}
`)
	patch := `dns:
  nameserver-end: [https://resolver.example/dns-query]
  nameserver-policy: {new.example: system}
rules-start: [FIRST]
+rules: [SECOND]
rules-merge: [MERGED]
rules-end: [LAST]
proxy-groups-end:
  - {name: Group, type: select}
<custom-end>: literal
`
	raw, err := Apply(source, patch)
	if err != nil {
		t.Fatal(err)
	}
	got, err := mapping(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	want, err := mapping(`dns:
  enable: true
  nameserver: [system, https://resolver.example/dns-query]
  nameserver-policy: {new.example: system}
rules: [FIRST, SECOND, DOMAIN, MERGED, LAST, MATCH]
proxy-groups:
  - {name: Keep, type: select}
  - {name: Group, type: select}
custom-end: literal
`)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected runtime YAML:\n%s", raw)
	}
}

func TestApplyEmptyOrInvalidOverride(t *testing.T) {
	source := []byte("\xef\xbb\xbf# comment\r\nmode: rule\r\n")
	for _, patch := range []string{"", "  \n", "{}"} {
		raw, err := Apply(source, patch)
		if err != nil || !bytes.Equal(raw, source) {
			t.Fatalf("empty patch %q changed the original bytes: %q, %v", patch, raw, err)
		}
	}
	for _, patch := range []string{"[rule]", "dns: [", "mode: rule\n---\nmode: global"} {
		if _, err := Apply(source, patch); err == nil {
			t.Fatalf("accepted invalid patch %q", patch)
		}
	}
}
