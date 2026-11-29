package gemini

import (
	"testing"

	"github.com/verikod/hector/pkg/model"
)

func TestBuildConfigHonorsTemperatureSwitch(t *testing.T) {
	temp := 0.4
	off := false
	on := true

	disabled := &geminiModel{
		name:               "gemini-2.5-pro",
		temperature:        &temp,
		temperatureEnabled: &off,
	}
	without := disabled.buildConfig(&model.GenerateConfig{Temperature: &temp}, nil, nil)
	if without.Temperature != nil {
		t.Fatalf("temperature = %v, want omitted", *without.Temperature)
	}

	enabled := &geminiModel{
		name:               "gemini-2.5-pro",
		temperatureEnabled: &on,
	}
	with := enabled.buildConfig(nil, nil, nil)
	if with.Temperature == nil || *with.Temperature != float32(model.DefaultTemperature) {
		t.Fatalf("temperature = %v, want %v", with.Temperature, model.DefaultTemperature)
	}
}
