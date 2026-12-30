import type { UnSpeechOptions, VoiceProviderWithExtraOptions } from '../types'
import type { SpeechProviderWithExtraOptions } from '../types/speech'

import { objCamelToSnake } from '../utils/http'
import { createSpeechModel } from '../utils/speech-model'

export interface UnAlibabaCloudOptions {
  /**
   * Model Studio region of the API key. `ap-southeast-1` (Singapore) is the
   * international console. It offers only the `cosyvoice-v3` models.
   * @default 'cn-beijing'
   */
  region?: 'cn-beijing' | 'ap-southeast-1'

  /**
   * Speech pitch. Range: 0.5 to 2.0.
   * @default 1.0
   */
  pitch?: number
  /**
   * Speech rate. Range: 0.5 to 2.0.
   * @default 1.0
   */
  rate?: number
  /**
   * Sampling rate of the synthesized audio.
   * @default 22050
   */
  sampleRate?: 8000 | 16000 | 22050 | 24000 | 44100 | 48000 | number
  /**
   * Volume of the synthesized audio. Range: 0 to 100.
   * @default 50
   */
  volume?: number
}

/**
 * [Alibaba Cloud / 阿里云 通义听悟](https://tingwu.aliyun.com/) provider for [UnSpeech](https://github.com/moeru-ai/unspeech)
 * only.
 *
 * [UnSpeech](https://github.com/moeru-ai/unspeech) is a open-source project that provides a
 * OpenAI-compatible audio & speech related API that can be used with various providers such
 * as ElevenLabs, Azure TTS, Google TTS, etc.
 *
 * @param apiKey - Alibaba Cloud AccessKey Token (see https://help.aliyun.com/document_detail/72153.html)
 * @param baseURL - UnSpeech Instance URL
 * @returns SpeechProviderWithExtraOptions & VoiceProviderWithExtraOptions
 */
export function createUnAlibabaCloud(apiKey: string, baseURL = 'http://localhost:5933/v1/') {
  const toUnSpeechOptions = (options: UnAlibabaCloudOptions): UnSpeechOptions => {
    const { pitch, rate, region, sampleRate, volume } = options

    const extraBody: Record<string, unknown> = {
      pitch,
      rate,
      region,
      sampleRate,
      volume,
    }

    // Remove undefined values before converting keys
    Object.keys(extraBody).forEach(key => extraBody[key] === undefined && delete extraBody[key])

    return { extraBody: objCamelToSnake(extraBody) }
  }

  const speechProvider: SpeechProviderWithExtraOptions<
    /** @see https://help.aliyun.com/zh/model-studio/text-to-speech */
    'cosyvoice-v3-flash' | 'cosyvoice-v3-plus' | 'cosyvoice-v2' | `cosyvoice-${string}`,
    UnAlibabaCloudOptions
  > = {
    speech: (model, options) => createSpeechModel({
      ...(options ? toUnSpeechOptions(options) : {}),
      apiKey,
      baseURL,
      // Pass the CosyVoice model name, for example "cosyvoice-v3-flash".
      // The backend adds the task group, task, and function fields.
      model: `alibaba/${model}`,
    }),
  }

  const voiceProvider: VoiceProviderWithExtraOptions<UnAlibabaCloudOptions> = {
    voice: (options) => {
      let adjustedBaseURL = baseURL
      if (adjustedBaseURL.endsWith('v1/')) {
        adjustedBaseURL = adjustedBaseURL.slice(0, -3)
      }
      else if (adjustedBaseURL.endsWith('v1')) {
        adjustedBaseURL = adjustedBaseURL.slice(0, -2)
      }

      return {
        query: options?.region ? `provider=alibaba&region=${options.region}` : 'provider=alibaba',
        ...(options ? toUnSpeechOptions(options) : {}),
        apiKey,
        baseURL: adjustedBaseURL,
      }
    },
  }

  return {
    ...speechProvider,
    ...voiceProvider,
  }
}
