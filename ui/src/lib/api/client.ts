import { isAbortError } from '../errors'

export class ApiError extends Error {
  status: number
  detail: unknown

  constructor(message: string, status: number, detail?: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.detail = detail
  }
}

interface Envelope<T> {
  message: string
  data: T
  status: number
}

async function readPayload(response: Response): Promise<unknown> {
  const text = await response.text()
  if (!text) return null
  try {
    return JSON.parse(text)
  } catch {
    return null
  }
}

/** CDMS API client. Responses are wrapped in `{ message, data, status }`. */
export async function request<T>(url: string, options: RequestInit = {}): Promise<T> {
  let response: Response
  try {
    response = await fetch(url, options)
  } catch (error) {
    if (isAbortError(error)) throw error
    throw new ApiError('Không kết nối được tới service. Kiểm tra backend đã chạy chưa.', 0)
  }

  const payload = await readPayload(response)

  if (!response.ok) {
    const body = payload as { message?: string; error?: string; detail?: unknown } | null
    const message = body?.message || body?.error || `Yêu cầu thất bại (HTTP ${response.status})`
    throw new ApiError(message, response.status, body?.detail ?? body)
  }

  if (payload === null || typeof payload !== 'object') {
    throw new ApiError('Phản hồi từ service không hợp lệ.', response.status)
  }

  return (payload as Envelope<T>).data
}

/** Inventory emulator client. Responses are plain JSON (no envelope). */
export async function emulatorRequest<T>(url: string, options: RequestInit = {}): Promise<T> {
  let response: Response
  try {
    response = await fetch(url, options)
  } catch (error) {
    if (isAbortError(error)) throw error
    throw new ApiError('Không kết nối được tới Inventory Emulator.', 0)
  }

  const payload = (await response.json().catch(() => null)) as
    | { error?: string; detail?: unknown }
    | T
    | null

  if (!response.ok) {
    const body = payload as { error?: string; detail?: unknown } | null
    throw new ApiError(body?.error || `Emulator lỗi HTTP ${response.status}`, response.status, body?.detail)
  }

  if (payload === null) {
    throw new ApiError('Phản hồi từ Inventory Emulator không hợp lệ.', response.status)
  }

  return payload as T
}

export async function checkHealth(url: string): Promise<boolean> {
  try {
    const response = await fetch(url, { cache: 'no-store' })
    return response.ok
  } catch {
    return false
  }
}

export function query(params: Record<string, string | number | undefined>): string {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') {
      search.set(key, String(value))
    }
  }
  const raw = search.toString()
  return raw ? `?${raw}` : ''
}
