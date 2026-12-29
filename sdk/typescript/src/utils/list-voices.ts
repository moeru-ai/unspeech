import type { Voice } from '../types/voice'
import type { StringFetch } from './http'

import { UnSpeechAPIError } from './generate-speech-response'
import { requestHeaders, requestURL } from './http'

export interface ListVoicesOptions {
  abortSignal?: AbortSignal
  apiKey?: string
  baseURL: string | URL
  fetch?: StringFetch | typeof globalThis.fetch
  headers?: Headers | Record<string, string | undefined>
  query?: string
}

export interface ListVoicesResponse {
  voices: Voice[]
  /** Number of voices that match the filters across all pages. Only paginated catalogs (Fish Audio) set it. */
  total?: number
  /** Whether a later page exists, when the provider says so. */
  has_more?: boolean
}

export async function listVoices(options: ListVoicesOptions): Promise<Voice[]> {
  const fetchImpl = options.fetch ?? globalThis.fetch
  const response = await fetchImpl(requestURL(options.query ? `api/voices?${options.query}` : 'api/voices', options.baseURL).toString(), {
    headers: requestHeaders(options.headers, options.apiKey),
    method: 'GET',
    signal: options.abortSignal,
  })

  if (!response.ok) {
    const responseBody = await response.text().catch(() => '')
    throw new UnSpeechAPIError(`unspeech voices ${response.status}: ${responseBody.slice(0, 256)}`, {
      requestBody: '',
      response,
      responseBody,
    })
  }

  const data = await response.json() as ListVoicesResponse
  return data.voices
}
