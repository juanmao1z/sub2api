// @vitest-environment node
import { describe, expect, it, vi } from 'vitest'
import { keysAPI } from '@/api/keys'
import { openKey, sealKey } from './seal'

const { get, post, put, del } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), put: vi.fn(), del: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: { get, post, put, delete: del } }))

describe('owned key security', () => {
  it('encrypts a version 1 backup locally, keeps the grant in headers and reads the backup', async () => {
    const sample = 'sk-example-only'
    const password = 'fixture-password'
    const seal = await sealKey(sample, password)
    expect(seal).toMatchObject({ version: 1, kdf: { algo: 'PBKDF2-SHA256', iterations: 310000 } })
    expect(atob(seal.kdf.salt)).toHaveLength(16)
    expect(atob(seal.sealed)).toHaveLength(12 + sample.length + 16)
    put.mockResolvedValue({ data: { sealed: true } })
    await keysAPI.putSecretSeal(17, seal)
    expect(put).toHaveBeenCalledWith('/user/api-keys/17/secret-seal', seal)
    expect(JSON.stringify(put.mock.calls)).not.toContain(password)
    expect(JSON.stringify(put.mock.calls)).not.toContain(sample)
    post.mockResolvedValueOnce({ data: { grant: 'grant-fixture' } })
    get.mockResolvedValueOnce({ data: seal })
    const grant = await keysAPI.authorizeReveal(17, password)
    expect(post).toHaveBeenCalledWith('/user/api-keys/17/reveal-authorize', { password }, expect.any(Object))
    const stored = await keysAPI.getSecretSeal(17, grant)
    expect(get).toHaveBeenCalledWith('/user/api-keys/17/secret-seal', expect.objectContaining({ headers: { 'X-Reveal-Grant': 'grant-fixture' } }))
    expect(await openKey(stored, password)).toBe(sample)
    await expect(openKey(stored, 'incorrect')).rejects.toThrow()
    await expect(openKey({ ...stored, sealed: '' }, password)).rejects.toThrow('Invalid seal')
    del.mockResolvedValueOnce({ data: { deleted: true } })
    await keysAPI.deleteSecretSeal(17)
    expect(del).toHaveBeenCalledWith('/user/api-keys/17/secret-seal')
  })

  it('fails closed on missing password or authorization', async () => {
    post.mockClear()
    await expect(keysAPI.authorizeReveal(17, '')).rejects.toThrow()
    expect(post).not.toHaveBeenCalled()
    post.mockResolvedValueOnce({ data: {} })
    await expect(keysAPI.authorizeReveal(17, 'fixture')).rejects.toThrow()
  })

  it('sends visible IDs only, handles partial rotation and saves the data center preference', async () => {
    get.mockResolvedValue({ data: { items: [] } })
    const signal = new AbortController().signal
    await keysAPI.overview([1, 2], signal)
    await keysAPI.concurrency([1, 2], signal)
    for (const suffix of ['overview', 'concurrency']) expect(get).toHaveBeenCalledWith(`/keys/${suffix}`, { params: { ids: '1,2' }, signal })
    const results = [{ id: 1, status: 'ok' }, { id: 2, status: 'failed', error_code: 'ROTATE_FAILED' }]
    post.mockResolvedValueOnce({ data: { results } })
    expect((await keysAPI.batchRotate([1, 2])).results).toEqual(results)
    expect(post).toHaveBeenCalledWith('/keys/batch-rotate', { ids: [1, 2] })
    post.mockResolvedValueOnce({ data: { blocked: true } })
    expect((await keysAPI.blockDatacenterIPs(1)).blocked).toBe(true)
    expect(post).toHaveBeenCalledWith('/keys/1/block-datacenter-ips')
  })
})
