import { afterEach, describe, expect, it, vi } from 'vitest'

import { createUnMinimax } from './minimax'

describe('createUnMinimax', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('preserves the provider-prefixed model name', async () => {
    const fetchMock = vi.fn(async (_input: string, init?: RequestInit) => {
      const body = JSON.parse(init?.body as string) as { model: string }
      expect(body.model).toBe('minimax/speech-2.8-turbo')
      return new Response(new Uint8Array([1]), { headers: { 'content-type': 'audio/mpeg' } })
    })
    vi.stubGlobal('fetch', fetchMock)

    const provider = createUnMinimax('test-key')
    const model = provider.speech('minimax/speech-2.8-turbo')
    await model({ input: 'hi', voice: 'v1' })

    expect(fetchMock).toHaveBeenCalledOnce()
  })

  it('does not mutate the speech base URL after listing voices', async () => {
    const urls: string[] = []
    const fetchMock = vi.fn(async (input: string) => {
      urls.push(input)
      return new Response(new Uint8Array([1]), { headers: { 'content-type': 'audio/mpeg' } })
    })
    vi.stubGlobal('fetch', fetchMock)

    const provider = createUnMinimax('test-key', 'http://localhost:5933/v1/')
    expect(provider.voice().baseURL).toBe('http://localhost:5933/')

    const model = provider.speech('minimax/speech-2.8-turbo')
    await model({ input: 'hi', voice: 'v1' })
    expect(urls[0]).toBe('http://localhost:5933/v1/audio/speech')
  })

  it('nests provider options under extra_body without injecting stream_format', async () => {
    let body: Record<string, unknown> = {}
    const fetchMock = vi.fn(async (_input: string, init?: RequestInit) => {
      body = JSON.parse(init?.body as string) as Record<string, unknown>
      return new Response(new Uint8Array([1]), { headers: { 'content-type': 'audio/opus' } })
    })
    vi.stubGlobal('fetch', fetchMock)

    const provider = createUnMinimax('test-key')
    const model = provider.speech('minimax/speech-2.8-turbo', { sampleRate: 24000 })
    await model({ input: 'hi', voice: 'v1', providerOptions: { speech: { outputFormat: 'opus' } } })

    expect(body).toEqual({
      model: 'minimax/speech-2.8-turbo',
      input: 'hi',
      voice: 'v1',
      response_format: 'opus',
      extra_body: { sample_rate: 24000 },
    })
  })
})
