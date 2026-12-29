package alibaba

import (
	"context"
	"slices"
	"testing"
)

func TestListVoicesUsesCurrentCosyVoiceModels(t *testing.T) {
	t.Parallel()

	voices, err := ListVoices(context.Background())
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

	voices, err := ListVoices(context.Background())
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
