package anthropic

import (
	"testing"

	"github.com/verikod/hector/pkg/model"
)

func TestBuildRequestHonorsTemperatureSwitch(t *testing.T) {
	temp := 0.3
	off := false

	client, err := New(Config{
		APIKey:             "sk-test",
		Model:              "claude-sonnet-4-20250514",
		Temperature:        &temp,
		TemperatureEnabled: &off,
	})
	if err != nil {
		t.Fatal(err)
	}

	apiReq := client.buildRequest(&model.Request{}, false)
	if apiReq.Temperature != nil {
		t.Fatalf("temperature = %v, want omitted", *apiReq.Temperature)
	}

	on := true
	enabled, err := New(Config{
		APIKey:             "sk-test",
		Model:              "claude-sonnet-4-20250514",
		TemperatureEnabled: &on,
	})
	if err != nil {
		t.Fatal(err)
	}
	sent := enabled.buildRequest(&model.Request{}, false)
	if sent.Temperature == nil || *sent.Temperature != model.DefaultTemperature {
		t.Fatalf("temperature = %v, want %v", sent.Temperature, model.DefaultTemperature)
	}
}

func TestThinkingRequiresTemperature(t *testing.T) {
	off := false
	temp := 0.2
	client, err := New(Config{
		APIKey:             "sk-test",
		Model:              "claude-sonnet-4-20250514",
		Temperature:        &temp,
		TemperatureEnabled: &off,
		EnableThinking:     true,
	})
	if err != nil {
		t.Fatal(err)
	}

	apiReq := client.buildRequest(&model.Request{}, false)
	if apiReq.Temperature == nil || *apiReq.Temperature != thinkingTemperature {
		t.Fatalf("temperature = %v, want %v", apiReq.Temperature, thinkingTemperature)
	}
}
