package alibaba

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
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

// regionLabels maps a region to its name in the regions column of the voice list.
var regionLabels = map[string]string{ //nolint:gochecknoglobals
	regionBeijing:   "华北2（北京）",
	regionSingapore: "新加坡",
}

// ListVoices returns Alibaba's static voice catalogue embedded at build time.
// No credentials are required because Alibaba does not expose a public voices/list API.
// A non-empty region keeps only the voices offered in that region.
func ListVoices(_ context.Context, region string) ([]types.Voice, error) {
	var voicesResponse []VoicesResponseItem

	err := json.Unmarshal([]byte(voicesJSON), &voicesResponse)
	if err != nil {
		return nil, fmt.Errorf("alibaba: decode embedded voices: %w", err)
	}

	voices := make([]types.Voice, 0, len(voicesResponse))

	regionLabel := ""

	if region != "" {
		label, ok := regionLabels[region]
		if !ok {
			return nil, apierrors.NewErrBadRequest().WithDetail("unsupported alibaba region, use cn-beijing or ap-southeast-1")
		}

		regionLabel = label
	}

	for _, voice := range voicesResponse {
		if regionLabel != "" && !lo.Contains(voice.Regions, regionLabel) {
			continue
		}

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

func HandleVoices(c echo.Context, options mo.Option[types.VoicesRequestOptions]) mo.Result[any] {
	region := ""
	if opts, ok := options.Get(); ok && opts.ExtraQuery != nil {
		region = opts.ExtraQuery.Get("region")
	}

	voices, err := ListVoices(c.Request().Context(), region)
	if err != nil {
		var apiErr *apierrors.Error
		if errors.As(err, &apiErr) {
			return mo.Err[any](apiErr)
		}

		return mo.Err[any](apierrors.NewErrInternal().WithDetail(err.Error()).WithCaller())
	}

	return mo.Ok[any](types.ListVoicesResponse{Voices: voices})
}
