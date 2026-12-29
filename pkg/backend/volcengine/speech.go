package volcengine

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/moeru-ai/unspeech/pkg/apierrors"
	"github.com/moeru-ai/unspeech/pkg/backend/types"
	"github.com/moeru-ai/unspeech/pkg/utils"
	"github.com/samber/lo"
	"github.com/samber/mo"
)

// v3UnidirectionalEndpoint is the Volcengine V3 HTTP Chunked TTS endpoint.
// It takes the whole text in one request and returns audio in chunks.
// Declared as `var` so in-package tests can point it at a local server.
//
// https://www.volcengine.com/docs/6561/1598757
var v3UnidirectionalEndpoint = "https://openspeech.bytedance.com/api/v3/tts/unidirectional" //nolint:gochecknoglobals

const (
	resourceSeedTTS1        = "seed-tts-1.0"
	resourceSeedTTS1Concurr = "seed-tts-1.0-concurr"
	resourceSeedTTS2        = "seed-tts-2.0"
	resourceSeedICL1        = "seed-icl-1.0"
	resourceSeedICL1Concurr = "seed-icl-1.0-concurr"
	resourceSeedICL2        = "seed-icl-2.0"

	// v3CodeOK marks an audio or sentence chunk.
	v3CodeOK = 0
	// v3CodeFinished marks the last chunk of a successful synthesis.
	v3CodeFinished = 20000000
)

// v3ResourceIDs are the X-Api-Resource-Id values that the V3 TTS API accepts.
// A request model with one of these names selects that resource.
var v3ResourceIDs = []string{ //nolint:gochecknoglobals
	resourceSeedTTS1,
	resourceSeedTTS1Concurr,
	resourceSeedTTS2,
	resourceSeedICL1,
	resourceSeedICL1Concurr,
	resourceSeedICL2,
}

// v1ClusterResourceIDs maps the V1 `app.cluster` values of voice cloning to
// their V3 resource. The V1 `volcano_tts` cluster has no entry: its voices
// are 1.0 voices, and the voice catalog resolves them.
var v1ClusterResourceIDs = map[string]string{ //nolint:gochecknoglobals
	"volcano_icl":         resourceSeedICL1,
	"volcano_icl_concurr": resourceSeedICL1Concurr,
}

type v3HTTPRequest struct {
	User      map[string]any `json:"user,omitempty"`
	ReqParams v3HTTPParams   `json:"req_params"`
}

type v3HTTPParams struct {
	Text        string           `json:"text,omitempty"`
	SSML        string           `json:"ssml,omitempty"`
	Model       string           `json:"model,omitempty"`
	Speaker     string           `json:"speaker"`
	AudioParams v3ReqParamsAudio `json:"audio_params"`
	// Additions is a JSON object encoded as a string.
	Additions string `json:"additions,omitempty"`
}

type v3HTTPChunk struct {
	Code    int     `json:"code"`
	Message string  `json:"message"`
	Data    *string `json:"data"`
}

// HandleSpeech synthesizes the whole input through the V3 HTTP Chunked API
// and returns the joined audio.
//
// The V1 `/api/v1/tts` endpoint that this handler used before cannot use
// the 2.0 voices. The request still accepts the V1 fields of extra_body
// (`app`, `audio`, `request`) and maps them to V3.
func HandleSpeech(c echo.Context, options mo.Option[types.SpeechRequestOptions]) mo.Result[any] {
	opts := options.MustGet()

	token := strings.TrimPrefix(c.Request().Header.Get("Authorization"), "Bearer ")
	if token == "" {
		return mo.Err[any](apierrors.NewErrUnauthorized().WithDetail("missing Volcengine API key or access token in Authorization header"))
	}

	body, err := buildV3HTTPRequest(opts)
	if err != nil {
		return mo.Err[any](apierrors.NewErrInternal().WithDetail(err.Error()).WithCaller())
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return mo.Err[any](apierrors.NewErrInternal().WithDetail(err.Error()).WithCaller())
	}

	req, err := http.NewRequestWithContext(c.Request().Context(), http.MethodPost, v3UnidirectionalEndpoint, bytes.NewReader(payload))
	if err != nil {
		return mo.Err[any](apierrors.NewErrInternal().WithDetail(err.Error()).WithCaller())
	}

	req.Header.Set("Content-Type", "application/json")
	setV3AuthHeaders(req.Header, opts, token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return mo.Err[any](apierrors.NewErrBadGateway().WithDetail(err.Error()).WithError(err).WithCaller())
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= http.StatusBadRequest {
		return mo.Err[any](upstreamHTTPError(resp))
	}

	audio, err := readV3Audio(resp.Body)
	if err != nil {
		var apiErr *apierrors.Error
		if errors.As(err, &apiErr) {
			return mo.Err[any](apiErr)
		}

		return mo.Err[any](apierrors.NewErrBadGateway().WithDetail(err.Error()).WithError(err).WithCaller())
	}

	return mo.Ok[any](c.Blob(http.StatusOK, contentTypeForFormat(body.ReqParams.AudioParams.Format), audio))
}

// setV3AuthHeaders picks the V3 authentication of the caller's console.
// A caller that sends `app.appid` uses the old console: the Authorization
// token is its access token. Otherwise the token is a new console API key.
func setV3AuthHeaders(header http.Header, opts types.SpeechRequestOptions, token string) {
	if appID := utils.GetByJSONPath[string](opts.ExtraBody, "{ .app.appid }"); appID != "" {
		header.Set("X-Api-App-Id", appID)
		header.Set("X-Api-Access-Key", token)
	} else {
		header.Set("X-Api-Key", token)
	}

	requestID := utils.GetByJSONPath[string](opts.ExtraBody, "{ .request.reqid }")
	if requestID == "" {
		requestID = uuid.New().String()
	}

	header.Set("X-Api-Resource-Id", resolveResourceID(opts))
	header.Set("X-Api-Request-Id", requestID)
}

// resolveResourceID chooses X-Api-Resource-Id. The order is: extra_body
// `api_resource_id` (the field the streaming endpoint reads), a model named
// after a resource, the V1 voice cloning cluster, the voice catalog, and
// last seed-tts-2.0, the streaming default.
func resolveResourceID(opts types.SpeechRequestOptions) string {
	if resourceID := utils.GetByJSONPath[string](opts.ExtraBody, "{ .api_resource_id }"); resourceID != "" {
		return resourceID
	}

	if slices.Contains(v3ResourceIDs, opts.Model) {
		return opts.Model
	}

	if resourceID, ok := v1ClusterResourceIDs[utils.GetByJSONPath[string](opts.ExtraBody, "{ .app.cluster }")]; ok {
		return resourceID
	}

	if resourceID, ok := catalogResourceID(opts.Voice); ok {
		return resourceID
	}

	return resourceSeedTTS2
}

func buildV3HTTPRequest(opts types.SpeechRequestOptions) (v3HTTPRequest, error) {
	extra := opts.ExtraBody

	var openAISpeed *float64
	if opts.Speed != 0 {
		openAISpeed = &opts.Speed
	}

	audio := v3ReqParamsAudio{
		Format:  lo.Ternary(opts.ResponseFormat != "", opts.ResponseFormat, "mp3"),
		Emotion: utils.GetByJSONPath[string](extra, "{ .audio.emotion }"),
		// V1 called the sample rate `rate`.
		SampleRate: lo.FromPtr(lo.CoalesceOrEmpty(
			utils.GetByJSONPath[*int](extra, "{ .audio.sample_rate }"),
			utils.GetByJSONPath[*int](extra, "{ .audio.rate }"),
		)),
		BitRate:      lo.FromPtr(utils.GetByJSONPath[*int](extra, "{ .audio.bit_rate }")),
		EmotionScale: lo.FromPtr(utils.GetByJSONPath[*float64](extra, "{ .audio.emotion_scale }")),
		SpeechRate: v3Rate(
			utils.GetByJSONPath[*int](extra, "{ .audio.speech_rate }"),
			lo.CoalesceOrEmpty(utils.GetByJSONPath[*float64](extra, "{ .audio.speed_ratio }"), openAISpeed),
		),
		LoudnessRate: v3Rate(
			utils.GetByJSONPath[*int](extra, "{ .audio.loudness_rate }"),
			utils.GetByJSONPath[*float64](extra, "{ .audio.loudness_ratio }"),
		),
		EnableTimestamp: lo.FromPtr(utils.GetByJSONPath[*bool](extra, "{ .audio.enable_timestamp }")),
		EnableSubtitle:  lo.FromPtr(utils.GetByJSONPath[*bool](extra, "{ .audio.enable_subtitle }")),
	}

	params := v3HTTPParams{
		Model:       utils.GetByJSONPath[string](extra, "{ .model_variant }"),
		Speaker:     opts.Voice,
		AudioParams: audio,
	}

	if utils.GetByJSONPath[string](extra, "{ .request.text_type }") == "ssml" {
		params.SSML = opts.Input
	} else {
		params.Text = opts.Input
	}

	additions := buildV3Additions(extra)
	if len(additions) > 0 {
		encoded, err := json.Marshal(additions)
		if err != nil {
			return v3HTTPRequest{}, fmt.Errorf("volcengine: encode additions: %w", err)
		}

		params.Additions = string(encoded)
	}

	body := v3HTTPRequest{ReqParams: params}
	if uid := utils.GetByJSONPath[string](extra, "{ .user.uid }"); uid != "" {
		body.User = map[string]any{"uid": uid}
	}

	return body, nil
}

// v3AdditionFields lists where extra_body keeps each `req_params.additions`
// option, as a path of object keys. V1 kept them in `audio` and `request`.
var v3AdditionFields = []struct { //nolint:gochecknoglobals
	path []string
	key  string
}{
	{[]string{"audio", "explicit_language"}, "explicit_language"},
	{[]string{"audio", "context_language"}, "context_language"},
	{[]string{"request", "silence_duration"}, "silence_duration"},
	{[]string{"request", "disable_markdown_filter"}, "disable_markdown_filter"},
	{[]string{"request", "enable_latex_tn"}, "enable_latex_tn"},
	{[]string{"request", "cache_config"}, "cache_config"},
	{[]string{"section_id"}, "section_id"},
	{[]string{"context_texts"}, "context_texts"},
}

// buildV3Additions collects `req_params.additions`. A V3 `additions` object
// in extra_body wins over the V1 fields.
func buildV3Additions(extra map[string]any) map[string]any {
	additions := map[string]any{}

	for _, field := range v3AdditionFields {
		if value, ok := valueAtPath(extra, field.path); ok {
			additions[field.key] = value
		}
	}

	if v3Additions, ok := extra["additions"].(map[string]any); ok {
		maps.Copy(additions, v3Additions)
	}

	return additions
}

// valueAtPath reads a nested JSON value and keeps its decoded type.
func valueAtPath(object map[string]any, path []string) (any, bool) {
	var current any = object

	for _, key := range path {
		next, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}

		current, ok = next[key]
		if !ok || current == nil {
			return nil, false
		}
	}

	return current, true
}

// v3Rate returns a V3 rate in [-50, 100], where 0 is normal and 100 is twice
// as fast or loud. A V1 ratio (1.0 is normal, 2.0 is twice) maps to it.
func v3Rate(rate *int, ratio *float64) int {
	if rate != nil {
		return *rate
	}

	if ratio == nil || *ratio == 0 {
		return 0
	}

	return int(math.Round((*ratio - 1) * 100)) //nolint:mnd
}

// readV3Audio reads the JSON chunks of a V3 HTTP Chunked response and joins
// their audio. It returns an error for a failure chunk, or when the stream
// ends before the success chunk.
func readV3Audio(body io.Reader) ([]byte, error) {
	decoder := json.NewDecoder(body)

	var audio bytes.Buffer

	for {
		var chunk v3HTTPChunk

		err := decoder.Decode(&chunk)
		if errors.Is(err, io.EOF) {
			return nil, apierrors.NewErrBadGateway().WithDetail("volcengine stream ended before synthesis finished")
		}

		if err != nil {
			return nil, fmt.Errorf("volcengine: decode chunk: %w", err)
		}

		switch chunk.Code {
		case v3CodeOK:
			if chunk.Data == nil || *chunk.Data == "" {
				continue
			}

			decoded, err := base64.StdEncoding.DecodeString(*chunk.Data)
			if err != nil {
				return nil, fmt.Errorf("volcengine: decode audio: %w", err)
			}

			audio.Write(decoded)
		case v3CodeFinished:
			if audio.Len() == 0 {
				return nil, apierrors.NewErrBadGateway().WithDetail("volcengine returned no audio")
			}

			return audio.Bytes(), nil
		default:
			return nil, apierrors.NewUpstreamError(http.StatusBadGateway).
				WithDetailf("volcengine error %d: %s", chunk.Code, chunk.Message)
		}
	}
}

func upstreamHTTPError(resp *http.Response) *apierrors.Error {
	contentType := resp.Header.Get("Content-Type")

	switch {
	case strings.HasPrefix(contentType, "application/json"):
		return apierrors.NewUpstreamError(resp.StatusCode).
			WithDetail(utils.NewJSONResponseError(resp.StatusCode, resp.Body).OrEmpty().Error())
	case strings.HasPrefix(contentType, "text/"):
		return apierrors.NewUpstreamError(resp.StatusCode).
			WithDetail(utils.NewTextResponseError(resp.StatusCode, resp.Body).OrEmpty().Error())
	default:
		slog.Warn("unknown upstream error with unknown Content-Type",
			slog.Int("status", resp.StatusCode),
			slog.String("content_type", contentType),
			slog.String("content_length", resp.Header.Get("Content-Length")),
		)

		return apierrors.NewUpstreamError(resp.StatusCode).WithDetail("unknown Content-Type: " + contentType)
	}
}

func contentTypeForFormat(format string) string {
	switch format {
	case "pcm":
		return "audio/pcm"
	case "wav":
		return "audio/wav"
	case "ogg_opus", "opus":
		return "audio/ogg"
	default:
		return "audio/mpeg"
	}
}
