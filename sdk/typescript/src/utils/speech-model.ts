import type { SpeechModel } from '@xsai/audio'
import type { HttpOptions } from '@xsai/shared'

import type { StringFetch } from './http'

import { requestBody, requestHeaders, requestURL } from './http'

export interface UnSpeechModelOptions extends Omit<HttpOptions, 'fetch'> {
  fetch?: StringFetch | typeof globalThis.fetch
}

/**
 * Builds an `@xsai/audio` v1 compatible speech model that matches the unspeech
 * Go server's request contract: provider-specific options are nested under
 * `extra_body`, and the response `Content-Type` is left to the caller to inspect.
 */
export function createSpeechModel(options: UnSpeechModelOptions): SpeechModel {
  const { extraBody, ...httpOptions } = options
  const headers = httpOptions.headers

  return async (modelOptions) => {
    const fetchImpl = httpOptions.fetch ?? globalThis.fetch
    const body = requestBody({
      ...(extraBody !== undefined ? { extraBody } : {}),
      input: modelOptions.input,
      model: options.model,
      responseFormat: modelOptions.providerOptions?.speech?.outputFormat,
      speed: modelOptions.providerOptions?.speech?.speed,
      voice: modelOptions.voice,
    })
    const response = await fetchImpl(requestURL('audio/speech', httpOptions.baseURL).toString(), {
      body,
      headers: requestHeaders({
        'Content-Type': 'application/json',
        ...(headers instanceof Headers ? Object.fromEntries(headers.entries()) : headers),
      }, httpOptions.apiKey),
      method: 'POST',
      signal: modelOptions.signal,
    })

    return response
  }
}
