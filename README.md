# unSpeech

> Your Text-to-Speech Services, All-in-One.

## Features

unSpeech lets you use various online TTS with OpenAI-compatible API.

- [OpenAI Realtime](https://developers.openai.com/api/docs/guides/text-to-speech#generate-speech-with-realtime)
- [Microsoft / Azure AI Speech service](https://learn.microsoft.com/en-us/azure/ai-services/speech-service/text-to-speech)
- [Deepgram](https://developers.deepgram.com/docs/tts-rest)
- [Alibaba Cloud Model Studio / 阿里云百炼 / CosyVoice](https://www.alibabacloud.com/en/product/modelstudio)
- [Volcano Engine / 火山引擎语音技术](https://www.volcengine.com/product/voice-tech)
- [ElevenLabs](https://elevenlabs.io/docs/api-reference/text-to-speech/convert)
- [Fish Audio](https://docs.fish.audio/api-reference/endpoint/openapi-v1/text-to-speech)
- [MiniMax](https://platform.minimaxi.com/docs/guides/speech-t2a-http)
- [Koemotion (by Rinna)](https://koemotion.rinna.co.jp/)

## Getting Started

### Client

You can use unSpeech with most OpenAI clients.

The `model` parameter should be provider + model, e.g. `openai/gpt-realtime-2.1-mini`, `elevenlabs/eleven_multilingual_v2`.

### OpenAI

OpenAI shuts down `tts-1`, `tts-1-hd`, and `gpt-4o-mini-tts` on 2027-01-06. Their replacement, `gpt-realtime-2.1-mini`, only runs on the Realtime API. unSpeech keeps the `/v1/audio/speech` request shape and calls Realtime for you.

- `openai/tts-1`, `openai/tts-1-hd`, and `openai/gpt-4o-mini-tts` (with its dated snapshots) use `gpt-realtime-2.1-mini`. Other model names go to Realtime as they are.
- `response_format` accepts `wav` (the default) and `pcm` (24 kHz, 16-bit, mono, streamed). Other formats return an error.
- `voice` accepts `alloy`, `ash`, `ballad`, `coral`, `echo`, `sage`, `shimmer`, `verse`, `marin`, and `cedar`. `fable`, `nova`, and `onyx` return an error.
- `speed` accepts 0.25 to 1.5.
- `instructions` sets the voice style.
- The model reads the text, but it can change words. OpenAI notes this in its guide.

The `Authorization` header is auto-converted to the vendor's corresponding auth method, such as `xi-api-key`.

###### `curl`

```bash
curl http://localhost:5933/v1/audio/speech \
  -H "Authorization: Bearer $XI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "elevenlabs/eleven_multilingual_v2",
    "input": "Hello, World!",
    "voice": "9BWtsMINqrJLrRacOk9x",
  }' \
  --output speech.mp3
```

###### [`@xsai/generate-speech`](https://github.com/moeru-ai/xsai) (TypeScript)

```ts
import { generateSpeech } from '@xsai/generate-speech'

const speech = await generateSpeech({
  apiKey: 'YOUR_API_KEY',
  baseURL: 'http://localhost:5933/v1/',
  input: 'Hello, World!',
  model: 'elevenlabs/eleven_multilingual_v2',
  voice: '9BWtsMINqrJLrRacOk9x',
})
```

### Build

> require `go` 1.24+

```bash
git clone https://github.com/moeru-ai/unspeech.git
cd unspeech
go build -o ./result/unspeech ./cmd/unspeech
```

### Run

```bash
# http server started on [::]:5933
./result/unspeech
```

## Related Projects

Looking for something like unSpeech, but for local TTS? check it out:

- [erew123/alltalk_tts/alltalkbeta](https://github.com/erew123/alltalk_tts/tree/alltalkbeta)
- [astramind-ai/Auralis](https://github.com/astramind-ai/Auralis)
- [matatonic/openedai-speech](https://github.com/matatonic/openedai-speech)

Or to use free Edge TTS:

- [travisvn/openai-edge-tts](https://github.com/travisvn/openai-edge-tts)

## Similar Projects

- [orate](https://github.com/haydenbleasel/orate)

## License

[AGPL-3.0](./LICENSE)
