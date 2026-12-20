package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"gopkg.in/yaml.v2"
)

func writeFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "kubesim_conf.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestConfigReadsEveryField(t *testing.T) {
	p := writeFile(t, `
product_name: mme
product_type: epc
product_family: lte
product_release: "1.2"
feature_set1: [a, b]
feature_set2: [c]
enable_log: true
kubedge_server_port: ":6000"
kubedge_server_address: "10.0.0.1:6000"
`)
	var c Configdata
	c.Config("TEST", p)

	want := Configdata{
		Product_name:           "mme",
		Product_type:           "epc",
		Product_family:         "lte",
		Product_release:        "1.2",
		Feature_set1:           []string{"a", "b"},
		Feature_set2:           []string{"c"},
		Enable_log:             true,
		Kubedge_server_port:    ":6000",
		Kubedge_server_address: "10.0.0.1:6000",
	}
	if !reflect.DeepEqual(c, want) {
		t.Fatalf("got %+v\nwant %+v", c, want)
	}
}

func TestConfigAppliesServerDefaults(t *testing.T) {
	p := writeFile(t, "product_name: nr\n")
	var c Configdata
	c.Config("", p)

	if c.Product_name != "nr" {
		t.Errorf("Product_name = %q, want nr", c.Product_name)
	}
	if c.Kubedge_server_address != "192.168.2.101:30180" {
		t.Errorf("Kubedge_server_address = %q, want default", c.Kubedge_server_address)
	}
	if c.Kubedge_server_port != ":50051" {
		t.Errorf("Kubedge_server_port = %q, want default", c.Kubedge_server_port)
	}
	if c.Enable_log {
		t.Error("Enable_log defaulted to true")
	}
}

func TestConfigMissingFileKeepsDefaults(t *testing.T) {
	var c Configdata
	c.Config("TEST", filepath.Join(t.TempDir(), "absent.yaml"))

	if c.Kubedge_server_address != "192.168.2.101:30180" || c.Kubedge_server_port != ":50051" {
		t.Fatalf("missing file: got %+v, want server defaults only", c)
	}
	if c.Product_name != "" || c.Feature_set1 != nil {
		t.Fatalf("missing file populated product fields: %+v", c)
	}
}

func TestConfigdataYAMLRoundTrip(t *testing.T) {
	in := Configdata{
		Product_name:           "enb",
		Product_type:           "ran",
		Product_family:         "5g",
		Product_release:        "0.1.25",
		Feature_set1:           []string{"x"},
		Feature_set2:           []string{"y", "z"},
		Enable_log:             true,
		Kubedge_server_port:    ":50051",
		Kubedge_server_address: "127.0.0.1:50051",
	}
	out, err := yaml.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var c Configdata
	c.Config("TEST", writeFile(t, string(out)))
	if !reflect.DeepEqual(c, in) {
		t.Fatalf("round trip: got %+v\nwant %+v", c, in)
	}
}
