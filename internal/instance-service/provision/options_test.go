package provision

import (
	"testing"

	model "DBAssistant/internal/instance-service/models"
)

func TestValidateOptionsDefaultsAndTypes(t *testing.T) {
	t.Parallel()
	min := int64(1)
	specs := ProviderCapabilities{OptionKeys: map[string]OptionSpec{
		"machineCode": {Type: OptionTypeString, Default: "GE.LD.T2"},
		"mongosCpu":   {Type: OptionTypeInt, Default: int64(2), Min: &min},
		"enabled":     {Type: OptionTypeBool, Default: true},
		"zones":       {Type: OptionTypeStringList},
		"extra":       {Type: OptionTypeObject},
	}}
	options, err := ValidateOptions(specs, map[string]any{
		"mongosCpu": float64(3),
		"zones":     []any{"ap-guangzhou-3", "ap-guangzhou-6"},
		"extra":     map[string]any{"key": "value"},
	})
	if err != nil {
		t.Fatalf("ValidateOptions: %v", err)
	}
	if options["machineCode"] != "GE.LD.T2" || options["mongosCpu"] != int64(3) || options["enabled"] != true {
		t.Fatalf("unexpected normalized options: %+v", options)
	}
	if zones, ok := options["zones"].([]string); !ok || len(zones) != 2 {
		t.Fatalf("unexpected zones: %+v", options["zones"])
	}
}

func TestValidateOptionsRejectsInvalidInput(t *testing.T) {
	t.Parallel()
	min := int64(1)
	max := int64(4)
	specs := ProviderCapabilities{OptionKeys: map[string]OptionSpec{
		"count": {Type: OptionTypeInt, Min: &min, Max: &max},
		"mode":  {Type: OptionTypeString, Enum: []any{"a", "b"}},
		"flag":  {Type: OptionTypeBool, Required: true},
	}}
	cases := []struct {
		name    string
		options map[string]any
	}{
		{name: "unknown", options: map[string]any{"count": float64(2), "flag": true, "typo": "x"}},
		{name: "wrong type", options: map[string]any{"count": "2", "flag": true}},
		{name: "enum", options: map[string]any{"count": float64(2), "flag": true, "mode": "c"}},
		{name: "range", options: map[string]any{"count": float64(5), "flag": true}},
		{name: "required", options: map[string]any{"count": float64(2)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := ValidateOptions(specs, tc.options); err == nil {
				t.Fatalf("expected error for %+v", tc.options)
			}
		})
	}
}

func TestValidateOptionsCrossField(t *testing.T) {
	t.Parallel()
	caps := ProviderCapabilities{
		OptionKeys: map[string]OptionSpec{"shards": {Type: OptionTypeInt}},
		ValidateOptions: func(options map[string]any, req *model.CreateInstanceRequest) error {
			if options["shards"].(int64) > 1 && req.Topology.Mode != "SHARD" {
				return ErrSingleInstanceOnly
			}
			return nil
		},
	}
	options, err := ValidateOptions(caps, map[string]any{"shards": float64(2)})
	if err != nil {
		t.Fatalf("ValidateOptions: %v", err)
	}
	if err := caps.ValidateOptions(options, &model.CreateInstanceRequest{Topology: model.Topology{Mode: "REPLSET"}}); err == nil {
		t.Fatal("expected cross-field validation error")
	}
}
