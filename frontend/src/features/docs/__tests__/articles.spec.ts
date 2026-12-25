import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { buildArticles } from '../articles'

const { copyToClipboard } = vi.hoisted(() => ({ copyToClipboard: vi.fn().mockResolvedValue(true) }))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ locale: { value: 'en' } }) }
})

import DocsArticle from '@/components/docs/DocsArticle.vue'

const articleSet = (isZh = false) => buildArticles('https://docs.example.test/', isZh)

describe('docs article catalog', () => {
  it('keeps the required category order and starts with quick-start', () => {
    const articles = articleSet()
    expect(articles[0].id).toBe('quick-start')
    const categories = [...new Set(articles.map(article => article.category))]
    expect(categories).toEqual(['start', 'guides', 'media', 'integrations', 'account', 'reference'])
  })

  it('keeps agent setup metadata-only and includes native article pages', () => {
    const articles = articleSet()
    const setup = articles.find(article => article.id === 'agent-setup')
    expect(setup).toMatchObject({ category: 'integrations', metadataOnly: true, sections: [] })
    expect(articles.map(article => article.id)).toEqual(expect.arrayContaining([
      'codex', 'claude-code', 'chat-completions', 'image-generation', 'video-generation', 'models', 'manage-keys'
    ]))
  })

  it('localizes article copy and builds URLs from the supplied origin', () => {
    const english = articleSet(false)
    const chinese = articleSet(true)
    expect(english[0].title).toBe('Your first API request')
    expect(chinese[0].title).toBe('首次调用 API')
    expect(english[0].sections.find(section => section.id === 'first-request')?.code?.[0].code).toContain('https://docs.example.test/v1/chat/completions')
    expect(english.flatMap(article => article.sections).flatMap(section => section.code ?? []).some(sample => sample.code.includes('sk-'))).toBe(false)
  })

  it('renders intro, action slot, anchors, copy controls, and parameter tables', async () => {
    copyToClipboard.mockClear()
    const article = articleSet().find(item => item.id === 'chat-completions')!
    const wrapper = mount(DocsArticle, {
      props: { article, origin: 'https://docs.example.test' },
      slots: { actions: '<button data-testid="prompt-action">Ask</button>' }
    })

    expect(wrapper.get('h1').text()).toBe(article.title)
    expect(wrapper.get('[data-testid="prompt-action"]').exists()).toBe(true)
    expect(wrapper.get('#chat-request').exists()).toBe(true)
    expect(wrapper.find('table').exists()).toBe(true)
    await wrapper.get('.docs-article__quick-actions button').trigger('click')
    expect(copyToClipboard).toHaveBeenCalledWith('https://docs.example.test')
    await wrapper.get('.docs-article__code-heading button').trigger('click')
    expect(copyToClipboard).toHaveBeenLastCalledWith(article.sections[0].code?.[0].code)
  })
})
