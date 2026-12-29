package alibaba

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/labstack/echo/v4"
	"github.com/moeru-ai/unspeech/pkg/apierrors"
	"github.com/moeru-ai/unspeech/pkg/backend/types"
	"github.com/samber/lo"
	"github.com/samber/mo"
)

var (
	//go:embed voices.json
	voicesJSON string
)

// VoicesResponseItem is one system voice from the CosyVoice voice list.
// https://help.aliyun.com/zh/model-studio/cosyvoice-voice-list
type VoicesResponseItem struct {
	Name  string `json:"name"`
	Voice string `json:"voice"`
	// Models lists the CosyVoice models that accept this voice.
	Models    []string `json:"models"`
	Scenarios []string `json:"scenarios"`
	Trait     string   `json:"trait"`
	Age       string   `json:"age"`
	Languages []string `json:"languages"`
	// Instruct reports whether the voice accepts an instruction for emotion or dialect.
	Instruct        bool     `json:"instruct"`
	PreviewAudioURL string   `json:"preview_audio_url"`
	Regions         []string `json:"regions"`
}

// ListVoices returns Alibaba's static voice catalogue embedded at build time.
// No credentials are required because Alibaba does not expose a public voices/list API.
func ListVoices(_ context.Context) ([]types.Voice, error) {
	var voicesResponse []VoicesResponseItem

	err := json.Unmarshal([]byte(voicesJSON), &voicesResponse)
	if err != nil {
		return nil, fmt.Errorf("alibaba: decode embedded voices: %w", err)
	}

	voices := make([]types.Voice, 0, len(voicesResponse))

	for _, voice := range voicesResponse {
		voices = append(voices, types.Voice{
			ID:          voice.Voice,
			Name:        voice.Name,
			Description: voice.Trait,
			Labels: map[string]any{
				"tailoredScenarios": voice.Scenarios,
				"age":               voice.Age,
				"instruct":          voice.Instruct,
				"regions":           voice.Regions,
			},
			Tags: make([]string, 0),
			Formats: []types.VoiceFormat{
				// https://www.volcengine.com/docs/6561/1257584
				{Name: "MP3", Extension: ".mp3", MimeType: "audio/mp3", SampleRate: 8000, Bitrate: 16, FormatCode: "mp3"},  //nolint:mnd
				{Name: "MP3", Extension: ".mp3", MimeType: "audio/mp3", SampleRate: 16000, Bitrate: 16, FormatCode: "mp3"}, //nolint:mnd
				{Name: "MP3", Extension: ".mp3", MimeType: "audio/mp3", SampleRate: 22050, Bitrate: 16, FormatCode: "mp3"}, //nolint:mnd
				{Name: "MP3", Extension: ".mp3", MimeType: "audio/mp3", SampleRate: 24000, Bitrate: 16, FormatCode: "mp3"}, //nolint:mnd
				{Name: "MP3", Extension: ".mp3", MimeType: "audio/mp3", SampleRate: 44100, Bitrate: 16, FormatCode: "mp3"}, //nolint:mnd
				{Name: "MP3", Extension: ".mp3", MimeType: "audio/mp3", SampleRate: 48000, Bitrate: 16, FormatCode: "mp3"}, //nolint:mnd
				{Name: "PCM", Extension: ".pcm", MimeType: "audio/pcm", SampleRate: 8000, Bitrate: 16, FormatCode: "pcm"},  //nolint:mnd
				{Name: "PCM", Extension: ".pcm", MimeType: "audio/pcm", SampleRate: 16000, Bitrate: 16, FormatCode: "pcm"}, //nolint:mnd
				{Name: "PCM", Extension: ".pcm", MimeType: "audio/pcm", SampleRate: 22050, Bitrate: 16, FormatCode: "pcm"}, //nolint:mnd
				{Name: "PCM", Extension: ".pcm", MimeType: "audio/pcm", SampleRate: 24000, Bitrate: 16, FormatCode: "pcm"}, //nolint:mnd
				{Name: "PCM", Extension: ".pcm", MimeType: "audio/pcm", SampleRate: 44100, Bitrate: 16, FormatCode: "pcm"}, //nolint:mnd
				{Name: "PCM", Extension: ".pcm", MimeType: "audio/pcm", SampleRate: 48000, Bitrate: 16, FormatCode: "pcm"}, //nolint:mnd
				{Name: "WAV", Extension: ".wav", MimeType: "audio/wav", SampleRate: 8000, Bitrate: 16, FormatCode: "wav"},  //nolint:mnd
				{Name: "WAV", Extension: ".wav", MimeType: "audio/wav", SampleRate: 16000, Bitrate: 16, FormatCode: "wav"}, //nolint:mnd
				{Name: "WAV", Extension: ".wav", MimeType: "audio/wav", SampleRate: 22050, Bitrate: 16, FormatCode: "wav"}, //nolint:mnd
				{Name: "WAV", Extension: ".wav", MimeType: "audio/wav", SampleRate: 24000, Bitrate: 16, FormatCode: "wav"}, //nolint:mnd
				{Name: "WAV", Extension: ".wav", MimeType: "audio/wav", SampleRate: 44100, Bitrate: 16, FormatCode: "wav"}, //nolint:mnd
				{Name: "WAV", Extension: ".wav", MimeType: "audio/wav", SampleRate: 48000, Bitrate: 16, FormatCode: "wav"}, //nolint:mnd
			},
			CompatibleModels: voice.Models,
			PreviewAudioURL:  voice.PreviewAudioURL,
			Languages: lo.Map(voice.Languages, func(language string, _ int) types.VoiceLanguage {
				return types.VoiceLanguage{Title: language, Code: language}
			}),
		})
	}

	return voices, nil
}

func HandleVoices(c echo.Context, _ mo.Option[types.VoicesRequestOptions]) mo.Result[any] {
	voices, err := ListVoices(c.Request().Context())
	if err != nil {
		return mo.Err[any](apierrors.NewErrInternal().WithDetail(err.Error()).WithCaller())
	}

	return mo.Ok[any](types.ListVoicesResponse{Voices: voices})
}
