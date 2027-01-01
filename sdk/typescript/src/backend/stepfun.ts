import type { UnSpeechOptions, VoiceProviderWithExtraOptions } from '../types'
import type { SpeechProviderWithExtraOptions } from '../types/speech'

import { objCamelToSnake } from '../utils/http'
import { createSpeechModel } from '../utils/speech-model'

export interface UnStepfunOptions {
  /**
   * Selects a StepFun-defined API endpoint without exposing an arbitrary URL.
   *
   * Use `step-plan` for requests covered by a Step Plan subscription. Omit
   * this option, or use `default`, for StepFun's default speech endpoint.
   *
   * A gateway can set the `X-Unspeech-Stepfun-Endpoint-Profile` header on one
   * upstream instead. The header wins over this option.
   *
   * @default 'default'
   */
  endpointProfile?: 'default' | 'step-plan'
  /**
   * The language that StepFun reads the text in, for example `en` or `ja`.
   *
   * Without it, a short or mixed text, such as a digit next to Latin letters,
   * can be read in the language of the voice.
   */
  language?: 'zh' | 'en' | 'ja' | 'ko' | 'fr' | 'es' | string
  /**
   * Audio volume. Range: 0.1 to 2.0.
   *
   * @default 1
   */
  volume?: number
  /**
   * Voice labels for `step-tts-2` and `step-tts-mini`.
   *
   * Not supported by `stepaudio-3-tts` or `stepaudio-2.5-tts`. Use `instruction` instead.
   */
  voiceLabel?: {
    language?: '粤语' | '四川话' | '日语' | string
    emotion?: string
    style?: string
  }
  /**
   * Global natural-language guidance for `stepaudio-3-tts` (up to 500 characters)
   * and `stepaudio-2.5-tts` (up to 200 characters).
   */
  instruction?: string
  /**
   * Output sample rate.
   *
   * @default 24000
   */
  sampleRate?: 8000 | 16000 | 22050 | 24000 | 48000 | number
  pronunciationMap?: {
    tone: string[]
  }
  streamFormat?: 'audio' | 'sse'
  markdownFilter?: boolean
  /**
   * Text normalization strategy. `enhanced` reads numbers, units, and symbols more carefully.
   *
   * @default 'standard'
   */
  textNormalization?: 'standard' | 'enhanced'
}

function toUnSpeechOptions(options: UnStepfunOptions): UnSpeechOptions {
  return { extraBody: objCamelToSnake({ ...options }) }
}

/**
 * [StepFun / 阶跃星辰](https://platform.stepfun.com/) provider for
 * [UnSpeech](https://github.com/moeru-ai/unspeech).
 *
 * @param apiKey - StepFun API key
 * @param baseURL - UnSpeech Instance URL
 * @returns SpeechProviderWithExtraOptions
 */
export function createUnStepfun(apiKey: string, baseURL = 'http://localhost:5933/v1/') {
  const speechProvider: SpeechProviderWithExtraOptions<
    'stepfun/stepaudio-3-tts' | 'stepfun/stepaudio-2.5-tts' | 'stepfun/step-tts-2' | 'stepfun/step-tts-mini' | `stepfun/${string}`,
    UnStepfunOptions
  > = {
    speech: (model, options) => createSpeechModel({
      ...(options ? toUnSpeechOptions(options) : {}),
      apiKey,
      baseURL,
      model,
    }),
  }

  const voiceProvider: VoiceProviderWithExtraOptions<
    UnStepfunOptions
  > = {
    voice: (options) => {
      let adjustedBaseURL = baseURL
      if (adjustedBaseURL.endsWith('v1/')) {
        adjustedBaseURL = adjustedBaseURL.slice(0, -3)
      }
      else if (adjustedBaseURL.endsWith('v1')) {
        adjustedBaseURL = adjustedBaseURL.slice(0, -2)
      }

      return {
        query: 'provider=stepfun',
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
