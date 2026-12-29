export type StringFetch = (input: string, init: RequestInit) => Promise<Response>

export function requestURL(path: string, baseURL: string | URL): URL {
  const base = baseURL.toString()
  return new URL(path, base.endsWith('/') ? base : `${base}/`)
}

export function clean<T extends Record<string, unknown>>(obj: T): Partial<T> {
  return Object.fromEntries(Object.entries(obj).filter(([, v]) => v !== undefined)) as Partial<T>
}

const strCamelToSnake = (str: string) => str.replace(/[A-Z]/g, s => `_${s.toLowerCase()}`)

export function objCamelToSnake(obj: Record<string, unknown>): Record<string, unknown> {
  return Object.fromEntries(Object.entries(obj).map(([k, v]) => [strCamelToSnake(k), v]))
}

export function requestHeaders(headers?: Headers | Record<string, string | undefined>, apiKey?: string): Record<string, string> {
  return clean({
    Authorization: apiKey !== undefined ? `Bearer ${apiKey}` : undefined,
    ...(headers instanceof Headers ? Object.fromEntries(headers.entries()) : headers),
  }) as Record<string, string>
}

export function requestBody(body: Record<string, unknown>): string {
  return JSON.stringify(objCamelToSnake(clean({
    ...body,
    abortSignal: undefined,
    apiKey: undefined,
    baseURL: undefined,
    fetch: undefined,
    headers: undefined,
  })))
}
