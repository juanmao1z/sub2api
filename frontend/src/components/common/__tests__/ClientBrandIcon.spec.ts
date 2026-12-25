import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import ClientBrandIcon from '../ClientBrandIcon.vue'
import ModelIcon from '../ModelIcon.vue'

enableAutoUnmount(afterEach)

const clients = [
  'claude-code', 'claude-desktop', 'codex', 'gemini-cli', 'grok-build', 'deepseek-harness',
  'opencode', 'cursor', 'vscode', 'openclaw', 'chatbox', 'kelivo', 'rikkahub', 'cherry-studio',
  'cherry-studio-mobile', 'pi', 'cc-switch', 'ccswitch', 'magpie', 'ccswitch-ecosystem'
]

describe('ClientBrandIcon', () => {
  it.each(clients)('renders %s as a decorative inline brand SVG', (client) => {
    const icon = mount(ClientBrandIcon, { props: { client, size: 'lg' } })
    const svg = icon.get('svg')
    expect(svg.attributes('aria-hidden')).toBe('true')
    expect(svg.classes()).toContain('shrink-0')
    expect(svg.attributes('width')).toBe('24px')
    expect(svg.attributes('height')).toBe('24px')
    expect(icon.text()).toBe('')
    expect(icon.find('img, image, text, use').exists()).toBe(false)
    const fallback = mount(ClientBrandIcon, { props: { client: 'unknown' } })
    expect(svg.get('path').attributes('d')).not.toBe(fallback.get('path').attributes('d'))
  })

  it.each([['xs', 14], ['sm', 16], ['md', 20], ['lg', 24]] as const)('sizes %s icons consistently', (size, px) => {
    for (const client of ['  CoDeX ', 'cursor', 'unknown']) {
      const icon = mount(ClientBrandIcon, { props: { client, size } })
      const svg = icon.get('svg')
      expect(svg.attributes('width')).toBe(px + 'px')
      expect(svg.attributes('height')).toBe(px + 'px')
      expect(icon.text()).toBe('')
      if (client.trim() === 'CoDeX') expect(svg.get('path').attributes('fill')).toBe('currentColor')
    }
  })
})

function modelMark(model: string, platform?: string) {
  const icon = mount(ModelIcon, { props: { model, platform } })
  return icon.get('svg path').attributes()
}

describe('ModelIcon', () => {
  it.each([
    ['anthropic', 'claude-sonnet', '#D97757'],
    ['openai', 'gpt-4o', 'currentColor'],
    ['gemini', 'gemini-pro', '#4285F4'],
    ['antigravity', 'antigravity', '#4285F4'],
    ['grok', 'grok-4', 'currentColor'],
    ['deepseek', 'deepseek-v3', '#4D6BFE'],
    ['kimi', 'kimi-k2', 'currentColor'],
    ['zhipu', 'glm-4', '#3859FF'],
    ['minimax', 'minimax-m2', '#F23F5D'],
    ['ollama_cloud', 'ollama', 'currentColor'],
    ['opencode_go', 'opencode', 'currentColor']
  ])('uses %s only when the model is unrecognized', (platform, model, fill) => {
    const known = modelMark(model)
    expect(known.fill).toBe(fill)
    expect(modelMark(model.toUpperCase(), 'deepseek').d).toBe(known.d)
    expect(modelMark('custom-alias', ' ' + platform.toUpperCase() + ' ').d).toBe(known.d)
  })

  it.each(['midjourney', 'jina-embeddings', 'suno'])('uses theme color for %s', (model) => {
    expect(modelMark(model).fill).toBe('currentColor')
  })

  it('distinguishes Ollama from Meta Llama', () => {
    expect(modelMark('ollama').d).not.toBe(modelMark('llama-3').d)
  })
})
