package alibaba

import (
	"context"
	"slices"
	"testing"
)

func TestListVoicesUsesCurrentCosyVoiceModels(t *testing.T) {
	t.Parallel()

	voices, err := ListVoices(context.Background(), "")
	if err != nil {
		t.Fatalf("ListVoices returned error: %v", err)
	}

	if len(voices) == 0 {
		t.Fatal("ListVoices returned no voices")
	}

	currentModels := []string{"cosyvoice-v3-flash", "cosyvoice-v3-plus", "cosyvoice-v2"}
	seen := make(map[string]bool, len(voices))

	for _, voice := range voices {
		if seen[voice.ID] {
			t.Fatalf("duplicate voice id %q", voice.ID)
		}

		seen[voice.ID] = true

		if len(voice.CompatibleModels) == 0 {
			t.Fatalf("voice %q has no compatible models", voice.ID)
		}

		for _, model := range voice.CompatibleModels {
			if !slices.Contains(currentModels, model) {
				t.Fatalf("voice %q lists model %q", voice.ID, model)
			}
		}

		if len(voice.Languages) == 0 || voice.PreviewAudioURL == "" {
			t.Fatalf("voice %q is missing languages or preview audio", voice.ID)
		}
	}
}

func TestListVoicesMergesModelsForOneVoice(t *testing.T) {
	t.Parallel()

	voices, err := ListVoices(context.Background(), "")
	if err != nil {
		t.Fatalf("ListVoices returned error: %v", err)
	}

	for _, voice := range voices {
		if voice.ID != "longanyang" {
			continue
		}

		if !slices.Equal(voice.CompatibleModels, []string{"cosyvoice-v3-flash", "cosyvoice-v3-plus"}) {
			t.Fatalf("CompatibleModels = %v", voice.CompatibleModels)
		}

		if !slices.Equal([]string{voice.Languages[0].Code, voice.Languages[1].Code}, []string{"中文（普通话）", "英文"}) {
			t.Fatalf("Languages = %+v", voice.Languages)
		}

		return
	}

	t.Fatal("longanyang voice not found")
}

func TestListVoicesFiltersByRegion(t *testing.T) {
	t.Parallel()

	all, err := ListVoices(context.Background(), "")
	if err != nil {
		t.Fatalf("ListVoices returned error: %v", err)
	}

	singapore, err := ListVoices(context.Background(), regionSingapore)
	if err != nil {
		t.Fatalf("ListVoices returned error: %v", err)
	}

	if len(singapore) == 0 || len(singapore) >= len(all) {
		t.Fatalf("singapore voices = %d, all voices = %d", len(singapore), len(all))
	}

	for _, voice := range singapore {
		// Singapore offers only the cosyvoice-v3 models.
		if slices.Contains(voice.CompatibleModels, "cosyvoice-v2") {
			t.Fatalf("voice %q lists cosyvoice-v2, which Singapore does not offer", voice.ID)
		}
	}

	_, err = ListVoices(context.Background(), "us-east-1")
	if err == nil {
		t.Fatal("ListVoices accepted an unknown region")
	}
}

func TestInferenceEndpoint(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"":              "wss://dashscope.aliyuncs.com/api-ws/v1/inference",
		regionBeijing:   "wss://dashscope.aliyuncs.com/api-ws/v1/inference",
		regionSingapore: "wss://dashscope-intl.aliyuncs.com/api-ws/v1/inference",
	}

	for region, want := range cases {
		got, err := inferenceEndpoint(region)
		if err != nil || got != want {
			t.Fatalf("inferenceEndpoint(%q) = %q, %v", region, got, err)
		}
	}

	_, err := inferenceEndpoint("https://example.com")
	if err == nil {
		t.Fatal("inferenceEndpoint accepted an unknown region")
	}
}
