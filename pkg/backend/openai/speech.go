package openai

import (
	"bytes"
	"encoding/binary"
	"net/http"
	"slices"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/samber/mo"

	"github.com/moeru-ai/unspeech/pkg/apierrors"
	"github.com/moeru-ai/unspeech/pkg/backend/types"
)

// realtimeSpeechModel is the model OpenAI names as the replacement for every
// Speech API model it shuts down on 2027-01-06.
// https://developers.openai.com/api/docs/deprecations
const realtimeSpeechModel = "gpt-realtime-2.1-mini"

// speechModelReplacements maps the shut-down Speech API models to the
// Realtime model that replaces them, so existing `openai/tts-1` style
// requests keep working. Other model names go to Realtime unchanged.
var speechModelReplacements = map[string]string{
	"tts-1":                      realtimeSpeechModel,
	"tts-1-hd":                   realtimeSpeechModel,
	"gpt-4o-mini-tts":            realtimeSpeechModel,
	"gpt-4o-mini-tts-2025-03-20": realtimeSpeechModel,
	"gpt-4o-mini-tts-2025-12-15": realtimeSpeechModel,
}

// Realtime speed limits from `session.audio.output.speed`.
// https://developers.openai.com/api/reference/resources/realtime/client-events#session.update
const (
	minRealtimeSpeed = 0.25
	maxRealtimeSpeed = 1.5
)

type responseFormat string

const (
	responseFormatWAV responseFormat = "wav"
	responseFormatPCM responseFormat = "pcm"
)

// responseFormatContentTypes lists the formats this backend can return.
// Realtime returns raw PCM16 at 24 kHz, so only formats that wrap it without an
// encoder are available. An empty format returns WAV.
var responseFormatContentTypes = map[responseFormat]string{
	responseFormatWAV: "audio/wav",
	responseFormatPCM: "audio/pcm",
}

func resolveRealtimeModel(model string) string {
	if model == "" {
		return realtimeSpeechModel
	}

	if replacement, ok := speechModelReplacements[model]; ok {
		return replacement
	}

	return model
}

func resolveResponseFormat(format string) (responseFormat, *apierrors.Error) {
	if format == "" {
		return responseFormatWAV, nil
	}

	resolved := responseFormat(format)
	if _, ok := responseFormatContentTypes[resolved]; ok {
		return resolved, nil
	}

	return "", apierrors.NewErrInvalidArgument().
		WithDetailf("response_format %q is not supported: OpenAI Realtime returns 24 kHz PCM, so use wav or pcm", format).
		WithSourcePointer("/response_format")
}

func validateVoice(voice string) *apierrors.Error {
	if !slices.Contains(speechOnlyVoiceIDs, voice) {
		return nil
	}

	return apierrors.NewErrInvalidArgument().
		WithDetailf("voice %q is not available on OpenAI Realtime, choose one of: %s", voice, strings.Join(realtimeVoiceIDList(), ", ")).
		WithSourcePointer("/voice")
}

func validateSpeed(speed float64) *apierrors.Error {
	if speed == 0 || (speed >= minRealtimeSpeed && speed <= maxRealtimeSpeed) {
		return nil
	}

	return apierrors.NewErrInvalidArgument().
		WithDetailf("speed %g is out of range: OpenAI Realtime accepts %g to %g", speed, minRealtimeSpeed, maxRealtimeSpeed).
		WithSourcePointer("/speed")
}

// speechInstructions keeps the read-aloud rule first and adds the caller's
// `instructions` (the gpt-4o-mini-tts style field) after it.
func speechInstructions(options types.SpeechRequestOptions) string {
	style, _ := options.AsMap()["instructions"].(string)

	style = strings.TrimSpace(style)
	if style == "" {
		return readAloudInstructions
	}

	return readAloudInstructions + "\n\nVoice style: " + style
}

func HandleSpeech(c echo.Context, options mo.Option[types.SpeechRequestOptions]) mo.Result[any] {
	opt := options.MustGet()

	format, formatErr := resolveResponseFormat(opt.ResponseFormat)
	if formatErr != nil {
		return mo.Err[any](formatErr)
	}

	voiceErr := validateVoice(opt.Voice)
	if voiceErr != nil {
		return mo.Err[any](voiceErr)
	}

	speedErr := validateSpeed(opt.Speed)
	if speedErr != nil {
		return mo.Err[any](speedErr)
	}

	req := realtimeSpeechRequest{
		Model:         resolveRealtimeModel(opt.Model),
		Input:         opt.Input,
		Voice:         opt.Voice,
		Speed:         opt.Speed,
		Instructions:  speechInstructions(opt),
		Authorization: c.Request().Header.Get("Authorization"),
	}

	if format == responseFormatPCM {
		return streamPCM(c, req)
	}

	return bufferWAV(c, req)
}

// streamPCM sends audio as it arrives. The status line goes out with the first
// chunk, so errors before any audio still return a JSON error response.
func streamPCM(c echo.Context, req realtimeSpeechRequest) mo.Result[any] {
	res := c.Response()

	apiErr := synthesizeRealtime(c.Request().Context(), req, func(chunk []byte) error {
		if !res.Committed {
			res.Header().Set(echo.HeaderContentType, responseFormatContentTypes[responseFormatPCM])
			res.WriteHeader(http.StatusOK)
		}

		_, err := res.Write(chunk)
		if err != nil {
			return err
		}

		res.Flush()

		return nil
	})
	if apiErr != nil {
		return handleStreamError(c, apiErr)
	}

	if !res.Committed {
		return mo.Err[any](apierrors.NewErrBadGateway().WithDetail("OpenAI Realtime returned no audio").WithCaller())
	}

	return mo.Ok[any](nil)
}

// bufferWAV collects the whole clip first, because a WAV header carries the
// data length.
func bufferWAV(c echo.Context, req realtimeSpeechRequest) mo.Result[any] {
	pcm := new(bytes.Buffer)

	apiErr := synthesizeRealtime(c.Request().Context(), req, func(chunk []byte) error {
		_, err := pcm.Write(chunk)
		return err
	})
	if apiErr != nil {
		return mo.Err[any](apiErr)
	}

	if pcm.Len() == 0 {
		return mo.Err[any](apierrors.NewErrBadGateway().WithDetail("OpenAI Realtime returned no audio").WithCaller())
	}

	return mo.Ok[any](c.Blob(http.StatusOK, responseFormatContentTypes[responseFormatWAV], pcm16ToWAV(pcm.Bytes())))
}

func handleStreamError(c echo.Context, err *apierrors.Error) mo.Result[any] {
	if !c.Response().Committed {
		return mo.Err[any](err)
	}

	// Once audio bytes have been sent, an HTTP error response would corrupt the
	// stream. Abort the connection so Fetch/HTTP clients fail while reading the
	// body instead of accepting truncated audio as a successful 200 response.
	panic(http.ErrAbortHandler)
}

// pcm16ToWAV wraps mono PCM16 little-endian samples at 24 kHz in a WAV header.
func pcm16ToWAV(pcm []byte) []byte {
	const (
		channels      = 1
		bitsPerSample = 16
		bitsPerByte   = 8
		fmtChunkSize  = 16
		headerSize    = 44
		riffBaseSize  = 36
		formatPCM     = 1
	)

	blockAlign := channels * bitsPerSample / bitsPerByte
	byteRate := realtimeSampleRate * blockAlign
	size := uint32(len(pcm))

	wav := make([]byte, 0, headerSize+len(pcm))
	wav = append(wav, "RIFF"...)
	wav = binary.LittleEndian.AppendUint32(wav, riffBaseSize+size)
	wav = append(wav, "WAVEfmt "...)
	wav = binary.LittleEndian.AppendUint32(wav, fmtChunkSize)
	wav = binary.LittleEndian.AppendUint16(wav, formatPCM)
	wav = binary.LittleEndian.AppendUint16(wav, channels)
	wav = binary.LittleEndian.AppendUint32(wav, realtimeSampleRate)
	wav = binary.LittleEndian.AppendUint32(wav, uint32(byteRate))
	wav = binary.LittleEndian.AppendUint16(wav, uint16(blockAlign))
	wav = binary.LittleEndian.AppendUint16(wav, bitsPerSample)
	wav = append(wav, "data"...)
	wav = binary.LittleEndian.AppendUint32(wav, size)

	return append(wav, pcm...)
}
