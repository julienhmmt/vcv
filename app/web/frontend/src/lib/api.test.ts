import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { api, ApiError } from '$lib/api'

const fetchMock = vi.fn()

beforeEach(() => {
  fetchMock.mockReset()
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('api request helpers', () => {
  it('returns the parsed JSON body on success', async () => {
    fetchMock.mockResolvedValue(new Response(JSON.stringify({ version: '1' }), { status: 200 }))
    await expect(api.status()).resolves.toEqual({ version: '1' })
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/status',
      expect.objectContaining({ credentials: 'same-origin' }),
    )
  })

  it('throws ApiError carrying body.error on failure', async () => {
    fetchMock.mockResolvedValue(new Response(JSON.stringify({ error: 'nope' }), { status: 403 }))
    const err = await api.status().catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject({ status: 403, message: 'nope' })
  })

  it('void requests resolve without reading a success body', async () => {
    fetchMock.mockResolvedValue(new Response(null, { status: 204 }))
    await expect(api.adminLogout()).resolves.toBeUndefined()
    expect(fetchMock.mock.calls[0][1]).toMatchObject({ method: 'POST' })
  })

  it('void requests throw ApiError with a fallback message on non-JSON failure', async () => {
    fetchMock.mockResolvedValue(new Response('oops', { status: 500 }))
    await expect(api.adminLogout()).rejects.toMatchObject({
      status: 500,
      message: 'POST /api/admin/logout failed: 500',
    })
  })
})
