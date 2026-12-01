package mqtt

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"example.com/tuya-beacon-mesh-p2-controller/internal/state"
)

func TestDNDSwitch(t *testing.T) {
	opt := bridgeTestOptions()
	entries, err := discoveryEntries(opt)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Topic != opt.DiscoveryPrefix+"/switch/tuya_p2_test-lamp_dnd/config" {
			continue
		}
		var cfg struct {
			CommandTopic   string `json:"command_topic"`
			EntityCategory string `json:"entity_category"`
			StateTopic     string `json:"state_topic"`
		}
		if err := json.Unmarshal(entry.Payload, &cfg); err != nil {
			t.Fatal(err)
		}
		if cfg.EntityCategory != "config" {
			t.Fatalf("DND entity_category = %q, want config", cfg.EntityCategory)
		}
		if cfg.CommandTopic != opt.Prefix+"/dnd/set" || cfg.StateTopic != opt.Prefix+"/dnd/state" {
			t.Fatal(cfg)
		}
		st := state.Snapshot{Light: &state.LightState{}}
		if _, ok := stateTopics(opt, st)[cfg.StateTopic]; ok {
			t.Fatal("published unknown DND setting")
		}
		for payload, enabled := range map[string]bool{"ON": true, "OFF": false} {
			args, err := commandForTopic(opt.Prefix, cfg.CommandTopic, payload)
			if err != nil || !reflect.DeepEqual(args, []string{"dnd", strings.ToLower(payload)}) {
				t.Fatalf("%s: args=%v err=%v", payload, args, err)
			}
			st.Light.DoNotDisturb = &enabled
			if got := stateTopics(opt, st)[cfg.StateTopic]; got != payload {
				t.Fatalf("state %q, want %q", got, payload)
			}
		}
		return
	}
	t.Fatal("missing DND switch discovery")
}
