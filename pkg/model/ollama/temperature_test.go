package ollama

import (
	"testing"

	"github.com/verikod/hector/pkg/model"
)

func TestBuildRequestHonorsTemperatureSwitch(t *testing.T) {
	temp := 0.5
	off := false
	on := true

	disabled, err := New(Config{
		Model:              "qwen3",
		Temperature:        &temp,
		TemperatureEnabled: &off,
	})
	if err != nil {
		t.Fatal(err)
	}
	without := disabled.buildRequest(&model.Request{Config: &model.GenerateConfig{Temperature: &temp}}, false)
	if without.Options != nil {
		if _, ok := without.Options["temperature"]; ok {
			t.Fatalf("temperature = %v, want omitted", without.Options["temperature"])
		}
	}

	enabled, err := New(Config{
		Model:              "llama3.2",
		TemperatureEnabled: &on,
	})
	if err != nil {
		t.Fatal(err)
	}
	with := enabled.buildRequest(&model.Request{}, false)
	got, ok := with.Options["temperature"].(float64)
	if !ok || got != model.DefaultTemperature {
		t.Fatalf("temperature = %v, want %v", with.Options["temperature"], model.DefaultTemperature)
	}
}
