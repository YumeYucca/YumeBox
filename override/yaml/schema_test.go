package profileyaml

import (
	"encoding/json"
	"reflect"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestProfileMatchesTypedDecoder(t *testing.T) {
	const input = `id: &id 00123
tuic-server: {token: [*id, 1e5], users: {alice: *id}}
tun: {route-address-set: [*id], route-exclude-address-set: [00124]}
sniffer: {sniff: {HTTP: {ports: [0080]}}}
mixed-port: 7890.0
port: 8080.0
`
	type config struct {
		Tuic struct {
			Token []string
			Users map[string]string
		} `yaml:"tuic-server" json:"tuic-server"`
		Tun struct {
			Include []string `yaml:"route-address-set" json:"route-address-set"`
			Exclude []string `yaml:"route-exclude-address-set" json:"route-exclude-address-set"`
		}
		Sniffer struct {
			Sniff map[string]struct{ Ports []string }
		}
		MixedPort int `yaml:"mixed-port" json:"mixed-port"`
		Port      int
	}
	var want, got config
	if err := yaml.Unmarshal([]byte(input), &want); err != nil {
		t.Fatal(err)
	}
	data, err := Convert([]byte(input), "profile")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decoded %+v, want %+v", got, want)
	}
}

func TestConversionContexts(t *testing.T) {
	for _, tc := range []struct{ mode, source, want string }{
		{"parse", `secret: 123
dns: {enable: "off"}`, `{"dns":{"enable":"off"},"secret":123}`},
		{"profile", `secret: 123
dns: {enable: "off"}`, `{"dns":{"enable":false},"secret":"123"}`},
		{"override", `secret-force: 00123
<secret-force>: 123
tuic-server-merge: {+token: [00123], token-end: [00124], users: {alice-force: 00123}}`, `{"\u003csecret-force\u003e":123,"secret-force":"00123","tuic-server-merge":{"+token":["00123"],"token-end":["00124"],"users":{"alice-force":"00123"}}}`},
		{"profile", `proxy-providers: {a: {path: 123}, b: {path: '00123'}}
rule-providers: {c: {path: 456.0}, d: {path: 00123}}`, `{"proxy-providers":{"a":{"path":123},"b":{"path":"00123"}},"rule-providers":{"c":{"path":456.0},"d":{"path":83}}}`},
		{"host", `proxy-providers: {a: {path: 123}, b: {path: '00123'}}
rule-providers: {c: {path: 456.0}, d: {path: 00123}}`, `{"proxy-providers":{"a":{"path":"123"},"b":{"path":"00123"}},"rule-providers":{"c":{"path":"456"},"d":{"path":"83"}}}`},
	} {
		got, err := Convert([]byte(tc.source), tc.mode)
		if err != nil || !equalJSON(got, tc.want) {
			t.Errorf("%s: got %s (%v), want %s", tc.mode, got, err, tc.want)
		}
	}
}

func TestRealityShortIDKeepsNativeScalarType(t *testing.T) {
	assertParse(t, `proxies:
  - reality-opts: {short-id: 00124}
  - reality-opts: {short-id: !!str 00124}
`, `{"proxies":[{"reality-opts":{"short-id":84}},{"reality-opts":{"short-id":"00124"}}]}`)
}
