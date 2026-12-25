import { beforeEach, describe, expect, it, vi } from 'vitest'
import { getModelPlaza, type HomeModelPrice, type PlazaModel } from '../modelPlaza'
import { usageAPI } from '../usage'

const get = vi.hoisted(() => vi.fn())
vi.mock('../client', () => ({ apiClient: { get } }))

beforeEach(() => {
  get.mockReset().mockResolvedValue({ data: {} })
})

describe('user usage ranges', () => {
  it('keeps positional and filtered pagination with optional rolling range', async () => {
    await usageAPI.list(2, 10, 3)
    await usageAPI.list(2, 10, 3, { window: '24h' })
    await usageAPI.list({ window: '24h', model: 'sample' })
    expect(get.mock.calls).toEqual([
      ['/usage', { params: { page: 2, page_size: 10, api_key_id: 3 } }],
      ['/usage', { params: { page: 2, page_size: 10, api_key_id: 3, window: '24h' } }],
      ['/usage', { params: { window: '24h', model: 'sample' } }]
    ])
  })

  it('removes stale calendar dates only for rolling list and snapshot requests', async () => {
    const dates = { start_date: '2026-01-01', end_date: '2026-01-31' }
    const params = { ...dates, model: 'sample' }
    // Simulate a reused reactive filter whose runtime shape differs from its type.
    Object.assign(params, { window: '24h' })
    const signal = new AbortController().signal
    await usageAPI.query(params, { signal })
    await usageAPI.getDashboardSnapshotV2({ ...params, granularity: 'hour' })
    await usageAPI.getStats(params)
    await usageAPI.getDashboardTrend(params)
    await usageAPI.getDashboardModels(params)
    await usageAPI.getDashboardSnapshotV2(dates)
    expect(get.mock.calls).toEqual([
      ['/usage', { params: { model: 'sample', window: '24h' }, signal }],
      ['/usage/dashboard/snapshot-v2', { params: { model: 'sample', window: '24h', granularity: 'hour' } }],
      ['/usage/stats', { params: { ...dates, model: 'sample' } }],
      ['/usage/dashboard/trend', { params: { ...dates, model: 'sample' } }],
      ['/usage/dashboard/models', { params: { ...dates, model: 'sample' } }],
      ['/usage/dashboard/snapshot-v2', { params: dates }]
    ])
    expect(params).toEqual({ ...dates, model: 'sample', window: '24h' })
  })
})

it('preserves flat model capabilities, explicit false and null cache pricing', async () => {
  const model: PlazaModel = {
    name: 'sample', platform: 'example', pricing: null, official_pricing: null,
    context_window: 4096, max_output_tokens: 1024, reasoning: false, tool_call: true,
    input_modalities: ['text', 'image'], output_modalities: ['text']
  }
  const price: HomeModelPrice = { name: 'sample', platform: 'example', input: 1, output: 3, cache: null }
  get.mockResolvedValueOnce({ data: { groups: [{ models: [model] }], home_prices: [price] } })
  const signal = new AbortController().signal
  const plaza = await getModelPlaza({ signal })
  expect(get).toHaveBeenCalledWith('/model-plaza', { signal })
  expect(plaza.home_prices[0].cache).toBeNull()
  expect(plaza.groups[0].models[0].reasoning).toBe(false)
  expect(plaza.groups[0].models[0].input_modalities).toEqual(['text', 'image'])
})
