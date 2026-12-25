<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { remove, type Action, type Cell, type Section, type Translate } from './forms'
const props = defineProps<{ section: Section; display: (value: Cell) => string; tr: Translate }>()
defineEmits<{ open: [action: Action] }>()
const query = ref('')
const page = ref(1)
const size = 15
const hasActions = computed(() => props.section.rows.some(row => row.actions?.length))
const filtered = computed(() => {
  const search = query.value.trim().toLowerCase()
  return search ? props.section.rows.filter(row => row.cells.some(cell => props.display(cell).toLowerCase().includes(search))) : props.section.rows
})
const pages = computed(() => Math.ceil(filtered.value.length / size))
const visible = computed(() => filtered.value.slice((page.value - 1) * size, page.value * size))
watch(query, () => { page.value = 1 })
</script>

<template>
  <section class="ops-panel">
    <header class="ops-toolbar">
      <h2>{{ tr(...section.title) }}</h2>
      <div class="ops-buttons">
        <input v-if="section.rows.length > 5" v-model="query" type="search" :aria-label="tr('筛选', 'Filter') + ' ' + tr(...section.title)" :placeholder="tr('筛选…', 'Filter…')" />
        <button v-for="a in section.actions" :key="a.title[1]" type="button" @click="$emit('open', a)">{{ tr(...a.title) }}</button>
      </div>
    </header>
    <p v-if="!visible.length" class="ops-empty">{{ query ? tr('没有匹配项', 'No matching records') : tr('暂无记录', 'No records yet') }}</p>
    <div v-else class="ops-scroll">
      <table :aria-label="tr(...section.title)">
        <thead>
          <tr>
            <th v-for="label in section.labels" :key="label[1]" scope="col">{{ tr(...label) }}</th>
            <th v-if="hasActions" scope="col">{{ tr('操作', 'Actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(row, index) in visible" :key="index">
            <td v-for="(cell, i) in row.cells" :key="i" :data-label="tr(...section.labels[i])">
              <span :class="{ 'ops-badge': typeof cell === 'boolean' }">{{ display(cell) }}</span>
            </td>
            <td v-if="hasActions" :data-label="tr('操作', 'Actions')">
              <div class="ops-buttons">
                <button v-for="a in row.actions" :key="a.title[1]" type="button" :class="{ 'ops-error': a.title === remove }" @click="$emit('open', a)">{{ tr(...a.title) }}</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <footer v-if="pages > 1" class="ops-buttons">
      <button type="button" :disabled="page === 1" @click="page--">{{ tr('上一页', 'Previous') }}</button>
      <span>{{ page }} / {{ pages }}</span>
      <button type="button" :disabled="page === pages" @click="page++">{{ tr('下一页', 'Next') }}</button>
    </footer>
  </section>
</template>
