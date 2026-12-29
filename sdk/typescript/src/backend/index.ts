import type { UnSpeechOptions, VoiceProviderWithExtraOptions } from '../types'
import type { SpeechProviderWithExtraOptions } from '../types/speech'
import type { MicrosoftRegions } from './microsoft'

import { createSpeechModel } from '../utils/speech-model'

export * from './alibabacloud'
export * from './deepgram'
export * from './elevenlabs'
export * from './fishaudio'
export * from './microsoft'
export * from './minimax'
export * from './stepfun'
export * from './volcengine'

/** @see {@link https://github.com/moeru-ai/unspeech} */
export function createUnSpeech(apiKey: string, baseURL = 'http://localhost:5933/v1/') {
  const voiceProvider: VoiceProviderWithExtraOptions<
    {
      appId: string
      backend: 'volcano'
    } | {
      appId: string
      backend: 'volcengine'
    } | {
      backend: 'azure' | 'microsoft'
      region: MicrosoftRegions | string
    } | {
      backend:
        | 'ali'
        | 'alibaba'
        | 'alibaba-model-studio'
        | 'aliyun' | 'bailian' | 'deepgram' | 'elevenlabs' | 'fish' | 'fish-audio' | 'fishaudio' | 'koemotion' | 'minimax' | 'openai' | 'step' | 'stepfun'
    }
  > = {
    voice: (options) => {
      let adjustedBaseURL = baseURL
      if (adjustedBaseURL.endsWith('v1/')) {
        adjustedBaseURL = adjustedBaseURL.slice(0, -3)
      }
      else if (adjustedBaseURL.endsWith('v1')) {
        adjustedBaseURL = adjustedBaseURL.slice(0, -2)
      }

      if (options?.backend === 'microsoft' || options?.backend === 'azure') {
        return {
          apiKey,
          baseURL: adjustedBaseURL,
          query: `region=${options.region}&provider=${options.backend}`,
        }
      }

      return {
        apiKey,
        baseURL: adjustedBaseURL,
        query: `provider=${options?.backend}`,
      }
    },
  }

  const speechProvider: SpeechProviderWithExtraOptions<
    | `alibaba/${string}`
    | `aliyun/${string}`
    | `deepgram/${string}`
    | `elevenlabs/${string}`
    | `fishaudio/${string}`
    | `koemotion/${string}`
    | `minimax/${string}`
    | `openai/${string}`
    | `stepfun/${string}`
    | `volcano/${string}`
    | `volcengine/${string}`,
    UnSpeechOptions
  > = {
    speech: (model, options) => createSpeechModel({
      ...(options ?? {}),
      apiKey,
      baseURL,
      model,
    }),
  }

  return {
    ...speechProvider,
    ...voiceProvider,
  }
}
