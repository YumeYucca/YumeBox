package profileyaml

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestParseProfileUsesTypedScalarsAfterMerge(t *testing.T) {
	input := `defaults: &defaults
  enable: &setting on
  mode: 1
fallback: &fallback {enable: off, mode: 2, extra: yes}
secret: &secret 00123
external-controller: 0x123
external-controller-tls: true
external-controller-pipe: 00007
external-controller-unix: 2026-2-3
tun: {<<: [*defaults, *fallback], mode: 3}
dns: {<<: *defaults, enable: 'OFF'}
metadata: {dns: {enable: *setting}, secret: *secret}
`
	want := `{"defaults":{"enable":"on","mode":1},"dns":{"enable":false,"mode":1},"external-controller":"0x123","external-controller-pipe":"00007","external-controller-tls":"true","external-controller-unix":"2026-2-3","fallback":{"enable":"off","extra":"yes","mode":2},"metadata":{"dns":{"enable":"on"},"secret":83},"secret":"00123","tun":{"enable":true,"extra":"yes","mode":3}}`
	assertParse(t, input, want)
	assertParse(t, "dns: {enable: yes}\ntun: {enable: off}\nsecret: null\n", `{"dns":{"enable":true},"secret":null,"tun":{"enable":false}}`)
}

func TestParseGenericYAMLValues(t *testing.T) {
	input := `1: one
true: boolean
2026-2-3: 날짜
nested: [null, true, "00042", {}, [], 9007199254740993, 18446744073709551615, 18446744073709551616001]
stamp: !!timestamp 2001-12-14t21:59:43.10-05:00
timestamp-without-time: 2026-2-3
value: !custom 0123
`
	want := `{"1":"one","2026-2-3":"날짜","nested":[null,true,"00042",{},[],9007199254740993,18446744073709551615,18446744073709551616001],"stamp":"2001-12-14t21:59:43.10-05:00","timestamp-without-time":"2026-2-3","true":"boolean","value":"0123"}`
	assertParse(t, input, want)
	assertParse(t, "# empty document\n", "null")
	assertParse(t, "proxy-providers: {00123: {type: file}, '83': {type: http}}",
		`{"proxy-providers":{"00123":{"type":"file"},"83":{"type":"http"}}}`)
}

func TestParseRejectsInvalidYAML(t *testing.T) {
	for _, test := range []struct {
		name, input, errorText string
	}{
		{"duplicate key", "map: {x: 1, x: 2}", "already defined"},
		{"non-scalar key", "? [x, y]\n: value", "cannot unmarshal"},
		{"duplicate key across tags", "1: number\n!!str '1': string", "already defined"},
		{"invalid merge", "map: {<<: 1}", "map"},
		{"alias cycle", "loop: &loop [*loop]", "contains itself"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Convert([]byte(test.input), "parse"); err == nil || !strings.Contains(err.Error(), test.errorText) {
				t.Fatalf("Parse(%q) error = %v; want %q", test.input, err, test.errorText)
			}
		})
	}
}

func TestMarshalPreservesNumbersAndProtectsStrings(t *testing.T) {
	input := `{"data":[null,false,9007199254740993,18446744073709551616001,0.1234567890123456789012345,1e100],"strings":{"0007":"0007","bool":"on","date":"2026-02-03","empty":"","integer":"9007199254740993","null":"null","unicode":"日本語"}}`
	encoded, err := Marshal([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	assertParse(t, string(encoded), input)

	// Check the emitted strings with the upstream decoder, not the bridge's
	// profile coercions or its treatment of timestamps as strings.
	var decoded struct {
		Strings map[string]any
	}
	if err := yaml.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"0007": "0007", "bool": "on", "date": "2026-02-03", "empty": "",
		"integer": "9007199254740993", "null": "null", "unicode": "日本語",
	} {
		if got := decoded.Strings[key]; got != want {
			t.Errorf("strings[%q] = %v (%T); want %q", key, got, got, want)
		}
	}
}

func TestMarshalPreservesSchemaOrder(t *testing.T) {
	encoded, err := Marshal([]byte(`{"mode":"rule","dns":{"listen":"a","enable":true},"allow-lan":false}`))
	if err != nil {
		t.Fatal(err)
	}
	var document yaml.Node
	if err := yaml.Unmarshal(encoded, &document); err != nil {
		t.Fatal(err)
	}
	root := document.Content[0].Content
	if root[0].Value != "mode" || root[2].Value != "dns" || root[3].Content[0].Value != "listen" {
		t.Fatalf("lost schema order: %s", encoded)
	}
}

func TestMarshalRejectsTrailingJSON(t *testing.T) {
	if _, err := Marshal([]byte(`{} []`)); err == nil {
		t.Fatal("Marshal accepted two JSON values")
	}
}

func assertParse(t *testing.T, input, want string) {
	t.Helper()
	got, err := Convert([]byte(input), "profile")
	if err != nil {
		t.Fatal(err)
	}
	if !equalJSON(got, want) {
		t.Fatalf("Parse output:\n  got %s\n want %s", got, want)
	}
}

func equalJSON(got []byte, want string) bool {
	parse := func(raw string) (any, error) {
		decoder := json.NewDecoder(strings.NewReader(raw))
		decoder.UseNumber()
		var value any
		err := decoder.Decode(&value)
		return value, err
	}
	a, errA := parse(string(got))
	b, errB := parse(want)
	return errA == nil && errB == nil && reflect.DeepEqual(a, b)
}

func TestOrderedPoliciesKeepNativePairOrder(t *testing.T) {
	input := `dns:
  nameserver-policy:
    z.example: &original 9.9.9.9
    a.example: *original
    <<: 4.4.4.4
    z.example: 1.1.1.1
  proxy-server-nameserver-policy:
    z.example: 1.1.1.1
    a.example: 8.8.8.8
`
	want := `{"dns":{"nameserver-policy":{"z.example":"1.1.1.1","a.example":"9.9.9.9","\u003c\u003c":"4.4.4.4"},"proxy-server-nameserver-policy":{"z.example":"1.1.1.1","a.example":"8.8.8.8"}}}`
	got, err := Convert([]byte(input), "profile")
	if err != nil || string(got) != want {
		t.Fatalf("native policy order: got %s (%v), want %s", got, err, want)
	}
}
