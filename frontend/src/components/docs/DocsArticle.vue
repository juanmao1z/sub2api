<template>
  <div class="docs-article" :class="{ stepped: article.id === 'quick-start' }">
    <header class="docs-article__header">
      <h1>{{ article.title }}</h1>
      <p class="docs-article__intro">{{ article.description }}</p>
      <div class="docs-article__actions">
        <slot name="actions" />
      </div>
    </header>

    <div class="docs-article__quick-actions" role="group" :aria-label="labels.quickActions">
      <button type="button" @click="copy(apiBase)">{{ labels.copyBase }}</button>
      <button type="button" @click="copy(`${apiBase}/v1/models`)">{{ labels.copyModels }}</button>
    </div>

    <section
      v-for="section in article.sections"
      :id="section.id"
      :key="section.id"
      class="docs-article__section"
      :aria-labelledby="`${section.id}-title`"
    >
      <h2 :id="`${section.id}-title`">{{ section.title }}</h2>
      <p v-for="(paragraph, index) in section.paragraphs" :key="`paragraph-${index}`" class="docs-article__paragraph">
        {{ paragraph }}
      </p>
      <ul v-if="section.bullets?.length" class="docs-article__list">
        <li v-for="(bullet, index) in section.bullets" :key="`bullet-${index}`">{{ bullet }}</li>
      </ul>
      <div v-for="(sample, index) in section.code" :key="`code-${index}`" class="docs-article__code-wrap">
        <div class="docs-article__code-heading">
          <span>{{ sample.label || sample.language }}</span>
          <button type="button" @click="copy(sample.code)">{{ labels.copy }}</button>
        </div>
        <pre><code>{{ sample.code }}</code></pre>
      </div>
      <div v-if="section.table" class="docs-article__table-wrap">
        <table>
          <thead><tr><th v-for="column in section.table.columns" :key="column">{{ column }}</th></tr></thead>
          <tbody>
            <tr v-for="(row, rowIndex) in section.table.rows" :key="`row-${rowIndex}`">
              <td v-for="(cell, cellIndex) in row" :key="`cell-${cellIndex}`">{{ cell }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClipboard } from '@/composables/useClipboard'
import type { DocsArticleData } from '@/features/docs/articles'

const props = defineProps<{
  article: DocsArticleData
  origin: string
}>()

const { locale } = useI18n()
const { copyToClipboard } = useClipboard()
const apiBase = computed(() => props.origin.replace(/\/+$/, ''))
const labels = computed(() => locale.value.toLowerCase().startsWith('zh')
  ? { quickActions: '快捷操作', copyBase: '复制 API 地址', copyModels: '复制模型列表地址', copy: '复制' }
  : { quickActions: 'Quick actions', copyBase: 'Copy API base URL', copyModels: 'Copy model list URL', copy: 'Copy' })

const copy = (value: string) => {
  void copyToClipboard(value)
}
</script>

<style scoped>
.docs-article {
  min-width: 0;
  color: var(--ui-text);
}

.docs-article__header {
  margin-bottom: 1rem;
}

.docs-article h1 {
  margin: 0;
  color: var(--ui-text-highlighted);
  font-size: clamp(32px, 4vw, 38px);
  font-weight: 600;
  letter-spacing: -.028em;
  line-height: 1.2;
}

.docs-article__intro {
  max-width: 52rem;
  margin: 0.75rem 0 0;
  color: var(--ui-text-muted);
  font-size: 1rem;
  line-height: 1.75;
}

.docs-article__actions {
  margin-top: 1rem;
}

.docs-article__quick-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin: 1rem 0 2.5rem;
  border-bottom: 1px solid var(--ui-border);
  padding-bottom: 2rem;
}

.docs-article__quick-actions button,
.docs-article__code-heading button {
  border: 1px solid var(--ui-border);
  border-radius: var(--radius-pill);
  background: var(--ui-bg-muted);
  color: var(--ui-text);
  font-size: 0.8125rem;
  line-height: 1.25rem;
  cursor: pointer;
}

.docs-article__quick-actions button {
  padding: 0.375rem 0.75rem;
}

.docs-article__quick-actions button:hover,
.docs-article__code-heading button:hover {
  border-color: var(--ui-primary);
  color: var(--ui-primary);
}

.docs-article__section {
  margin: 0 0 2.5rem;
}

.stepped { counter-reset: step; }
.stepped section { position: relative; padding-left: 32px; margin-left: 13px; border-left: 1px solid var(--ui-border); }
.stepped section::before {
  counter-increment: step;
  content: counter(step);
  position: absolute;
  left: -14px;
  top: 2px;
  display: grid;
  place-items: center;
  width: 28px;
  height: 28px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--ui-border-accented);
  background: var(--ui-bg-muted);
  color: var(--ui-primary);
  font: 500 13px ui-monospace, monospace;
}
.docs-article h2 {
  margin: 0 0 0.75rem;
  color: var(--ui-text-highlighted);
  font-size: clamp(21px, 2vw, 24px);
  font-weight: 600;
  letter-spacing: -0.015em;
  line-height: 1.4;
}

.docs-article__paragraph,
.docs-article__list {
  max-width: 54rem;
  color: var(--ui-text);
  overflow-wrap: anywhere;
  font-size: 0.9375rem;
  line-height: 1.75;
}

.docs-article__paragraph {
  margin: 0.5rem 0;
}

.docs-article__list {
  margin: 0.75rem 0;
  padding-left: 1.35rem;
  list-style: disc;
}

.docs-article__list li + li {
  margin-top: 0.375rem;
}

.docs-article__code-wrap,
.docs-article__table-wrap {
  overflow: hidden;
  margin-top: 1rem;
  border: 1px solid var(--ui-border);
  border-radius: var(--radius-card);
  background: var(--ui-bg);
}

.docs-article__code-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.5rem 0.75rem;
  border-bottom: 1px solid var(--ui-border);
  color: var(--ui-text-muted);
  font-size: 0.75rem;
}

.docs-article__code-heading button {
  padding: 0.2rem 0.65rem;
}

.docs-article pre {
  overflow-x: auto;
  margin: 0;
  padding: 0.875rem 1rem;
  background: var(--ui-bg-muted);
  color: var(--ui-text);
  font: 0.8125rem/1.65 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  tab-size: 2;
}

.docs-article table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.875rem;
  line-height: 1.6;
  text-align: left;
}

.docs-article th,
.docs-article td {
  padding: 0.625rem 0.75rem;
  border-bottom: 1px solid var(--ui-border);
  vertical-align: top;
}

.docs-article th {
  background: var(--ui-bg-muted);
  color: var(--ui-text);
  font-weight: 600;
}

.docs-article td {
  color: var(--ui-text-muted);
}

.docs-article tbody tr:last-child td {
  border-bottom: 0;
}

@media (max-width: 640px) {
  .docs-article__section {
    margin-bottom: 2rem;
  }

  .docs-article__table-wrap {
    overflow-x: auto;
  }

  .stepped section { padding-left: 23px; }
  .docs-article table { overflow-wrap: anywhere; }
  .docs-article th, .docs-article td { padding: 9px; }
}
</style>
