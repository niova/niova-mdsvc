package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	yaml "gopkg.in/yaml.v3"

	cpLib "github.com/00pauln00/niova-mdsvc/controlplane/ctlplanefuncs/lib"
)

func TestConfigRoundTripKeepsUnknownKeys(t *testing.T) {
	in := `
gossip:
  ipaddr: ["127.0.0.1"]
  ports: [8000, 8004]
nisd_env:
  NIOVA_BLOCK_LOG: 4
nisd_paths:
  ctl_interface_path: /var/niova/ctl
nisd_config:
  - name: dev1
    init: true
    custom_key: kept
`
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(in), 0644); err != nil {
		t.Fatal(err)
	}
	var conf NisdCntrConfig
	if err := loadConfig(path, &conf); err != nil {
		t.Fatal(err)
	}
	data, err := yaml.Marshal(conf)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := yaml.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}

	if want := map[string]any{"NIOVA_BLOCK_LOG": 4}; !reflect.DeepEqual(out["nisd_env"], want) {
		t.Errorf("nisd_env = %v, want %v", out["nisd_env"], want)
	}
	if want := map[string]any{"ctl_interface_path": "/var/niova/ctl"}; !reflect.DeepEqual(out["nisd_paths"], want) {
		t.Errorf("nisd_paths = %v, want %v", out["nisd_paths"], want)
	}
	dev := out["nisd_config"].([]any)[0].(map[string]any)
	if dev["name"] != "dev1" || dev["init"] != true || dev["custom_key"] != "kept" {
		t.Errorf("nisd_config entry changed: %v", dev)
	}
	for _, port := range []string{"client_port", "peer_port"} {
		if v, ok := dev[port]; ok {
			t.Errorf("unset %s written as %v", port, v)
		}
	}
}

func TestApplyCPValues(t *testing.T) {
	config := Nisd{ID: "cfg", ClientPort: 1, PeerPort: 2, DevID: "dev1", InitDev: true, Args: "-s curl"}
	tests := []struct {
		name string
		info cpLib.Nisd
		args string
		want Nisd
	}{
		{"no cp data", cpLib.Nisd{}, "", config},
		{"zero client port", cpLib.Nisd{NetInfo: cpLib.NetInfoList{{IPAddr: "10.0.0.1"}}}, "", config},
		{"partial", cpLib.Nisd{ID: "cp", PeerPort: 20}, "",
			Nisd{ID: "cp", ClientPort: 1, PeerPort: 20, DevID: "dev1", InitDev: true, Args: "-s curl"}},
		{"full", cpLib.Nisd{ID: "cp", PeerPort: 20, NetInfo: cpLib.NetInfoList{{Port: 10}}}, "-g",
			Nisd{ID: "cp", ClientPort: 10, PeerPort: 20, DevID: "dev1", InitDev: true, Args: "-g"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := config
			if err := applyCPValues(&got, &tt.info, tt.args); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestApplyCPValuesRejectsMissingUUID(t *testing.T) {
	if err := applyCPValues(&Nisd{DevID: "dev1", InitDev: true}, &cpLib.Nisd{}, ""); err == nil {
		t.Error("expected an error when neither side has a uuid")
	}
}
