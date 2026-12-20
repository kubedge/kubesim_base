package connected

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"gopkg.in/yaml.v2"
)

func writeFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "connected_ue.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadconnectvalues(t *testing.T) {
	p := writeFile(t, `
connected:
  "001010000000001": enb1
  "001010000000002": enb2
`)
	var c Connecteddata
	c.Readconnectvalues("TEST", p)

	want := map[string]string{"001010000000001": "enb1", "001010000000002": "enb2"}
	if !reflect.DeepEqual(c.Connected, want) {
		t.Fatalf("got %v, want %v", c.Connected, want)
	}
}

func TestReadconnectvaluesEmptyAndMissing(t *testing.T) {
	cases := map[string]string{
		"empty map": writeFile(t, "connected: {}\n"),
		"no key":    writeFile(t, "other: 1\n"),
		"missing":   filepath.Join(t.TempDir(), "absent.yaml"),
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			var c Connecteddata
			c.Readconnectvalues("", p)
			if len(c.Connected) != 0 {
				t.Fatalf("got %v, want no entries", c.Connected)
			}
		})
	}
}

func TestReadconnectvaluesOverlaysExistingState(t *testing.T) {
	c := Connecteddata{Connected: map[string]string{"keep": "old", "imsi1": "old"}}
	c.Readconnectvalues("TEST", writeFile(t, "connected:\n  imsi1: new\n"))

	// yaml.v2 decodes into the existing map, so prior keys survive and
	// keys in the file win.
	want := map[string]string{"keep": "old", "imsi1": "new"}
	if !reflect.DeepEqual(c.Connected, want) {
		t.Fatalf("got %v, want %v", c.Connected, want)
	}
}

func TestConnecteddataYAMLRoundTrip(t *testing.T) {
	in := Connecteddata{Connected: map[string]string{"a": "1", "b": "2"}}
	out, err := yaml.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var c Connecteddata
	c.Readconnectvalues("TEST", writeFile(t, string(out)))
	if !reflect.DeepEqual(c, in) {
		t.Fatalf("round trip: got %+v, want %+v", c, in)
	}
}
