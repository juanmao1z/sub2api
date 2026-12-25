<template>
  <Teleport to="body">
    <Transition name="signal-dialog" appear>
      <div
        v-if="show"
        class="modal-overlay"
        :class="{ 'modal-headerless': headerless }"
        :style="{ zIndex }"
        :aria-labelledby="dialogId"
        role="dialog"
        aria-modal="true"
        @click.self="handleClose"
      >
        <!-- Modal panel -->
        <div ref="dialogRef" :class="['modal-content', widthClasses]" tabindex="-1" @click.stop>
          <!-- Header -->
          <div :class="headerless ? 'sr-only' : 'modal-header'">
            <h3 :id="dialogId" class="modal-title">{{ title }}</h3>
            <button
              v-if="showCloseButton && !headerless"
              type="button"
              class="modal-close -mr-2 inline-flex items-center justify-center p-2"
              aria-label="Close modal"
              @click="emit('close')"
            >
              <Icon name="x" size="md" />
            </button>
          </div>
          <!-- Body -->
          <div ref="modalBodyRef" class="modal-body">
            <slot></slot>
          </div>
          <!-- Footer -->
          <div v-if="$slots.footer" class="modal-footer">
            <slot name="footer"></slot>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script lang="ts">
let dialogIdCounter = 0
interface DialogEntry {
  readonly panel: HTMLElement | null
  readonly zIndex: number
  opener: HTMLElement | null
}
const openDialogs: DialogEntry[] = []
function topDialog() {
  return openDialogs.reduce<DialogEntry | undefined>((top, entry) =>
    !top || entry.zIndex >= top.zIndex ? entry : top, undefined)
}
</script>

<script setup lang="ts">
import { computed, watch, onBeforeUnmount, ref, nextTick } from 'vue'
import Icon from '@/components/icons/Icon.vue'

// 生成唯一ID以避免多个对话框时ID冲突
const dialogId = `modal-title-${++dialogIdCounter}`

// 焦点管理
const dialogRef = ref<HTMLElement | null>(null)
const modalBodyRef = ref<HTMLElement | null>(null)

type DialogWidth = 'narrow' | 'normal' | 'wide' | 'extra-wide' | 'full'

interface Props {
  show: boolean
  title: string
  width?: DialogWidth
  closeOnEscape?: boolean
  closeOnClickOutside?: boolean
  showCloseButton?: boolean
  headerless?: boolean
  zIndex?: number
}

const props = withDefaults(defineProps<Props>(), {
  width: 'normal',
  closeOnEscape: true,
  closeOnClickOutside: false,
  showCloseButton: true,
  zIndex: 50
})
const emit = defineEmits<{ close: [] }>()

const widthClasses = computed(() => {
  // Width guidance: narrow=confirm/short prompts, normal=standard forms,
  // wide=multi-section forms or rich content, extra-wide=analytics/tables,
  // full=full-screen or very dense layouts.
  const widths: Record<DialogWidth, string> = {
    narrow: 'max-w-md',
    normal: 'max-w-lg',
    wide: 'w-full sm:max-w-2xl md:max-w-3xl lg:max-w-4xl',
    'extra-wide': 'w-full sm:max-w-3xl md:max-w-4xl lg:max-w-5xl xl:max-w-6xl',
    full: 'w-full sm:max-w-4xl md:max-w-5xl lg:max-w-6xl xl:max-w-7xl'
  }
  return widths[props.width]
})

const entry: DialogEntry = {
  get panel() { return dialogRef.value },
  get zIndex() { return props.zIndex },
  opener: null
}

function handleClose() {
  if (props.closeOnClickOutside && topDialog() === entry) emit('close')
}

function tabbableElements(panel: HTMLElement) {
  return Array.from(panel.querySelectorAll<HTMLElement>(
    'button, [href], input, select, textarea, [tabindex], [contenteditable="true"]'
  )).filter(el => {
    if (el.tabIndex < 0 || el.matches(':disabled, [type="hidden"]') || el.closest('[hidden], [inert]')) return false
    for (let node: HTMLElement | null = el; node && node !== panel; node = node.parentElement) {
      const style = getComputedStyle(node)
      if (style.display === 'none' || style.visibility === 'hidden') return false
    }
    return true
  })
}

function focusPanel(panel: HTMLElement) {
  const elements = tabbableElements(panel)
  const target = elements.find(el => el.hasAttribute('autofocus')) ?? elements[0] ?? panel
  target.focus({ preventScroll: true })
}

function handleKeydown(event: KeyboardEvent) {
  if (event.defaultPrevented || event.isComposing || topDialog() !== entry) return
  if (event.key === 'Escape') {
    event.preventDefault()
    if (props.closeOnEscape) emit('close')
    return
  }
  const panel = entry.panel
  if (event.key !== 'Tab' || !panel) return
  const elements = tabbableElements(panel)
  const first = elements[0] ?? panel
  const last = elements[elements.length - 1] ?? panel
  const active = document.activeElement
  if (!panel.contains(active) || active === panel || active === (event.shiftKey ? first : last)) {
    event.preventDefault()
    const target = event.shiftKey ? last : first
    target.focus()
  }
}

function releaseDialog() {
  const index = openDialogs.indexOf(entry)
  if (index < 0) return
  const wasTop = topDialog() === entry
  openDialogs.splice(index, 1)
  document.removeEventListener('keydown', handleKeydown)
  if (!openDialogs.length) document.body.classList.remove('modal-open')

  // A parent can be unmounted before its nested dialog.
  for (const dialog of openDialogs) {
    if (entry.panel?.contains(dialog.opener)) dialog.opener = entry.opener
  }
  const parent = topDialog()?.panel
  if (wasTop) {
    if (entry.opener?.isConnected && (!parent || parent.contains(entry.opener))) {
      entry.opener.focus({ preventScroll: true })
    } else if (parent) {
      focusPanel(parent)
    }
  }
  entry.opener = null
}

// Prevent body scroll when modal is open and manage focus
watch(() => props.show, async (show) => {
  if (!show) return releaseDialog()
  entry.opener = document.activeElement instanceof HTMLElement ? document.activeElement : null
  openDialogs.push(entry)
  document.body.classList.add('modal-open')
  document.addEventListener('keydown', handleKeydown)
  await nextTick()
  if (modalBodyRef.value) modalBodyRef.value.scrollTop = 0
  if (entry.panel && topDialog() === entry) focusPanel(entry.panel)
}, { immediate: true })

onBeforeUnmount(releaseDialog)
</script>

<style scoped>
.modal-overlay {
  --veil: rgb(0 0 0 / 48%);
  background: var(--veil);
  backdrop-filter: none;
}
.modal-content {
  background: var(--ui-bg);
  border: 1px solid var(--ui-border);
  color: var(--ui-text);
  box-shadow: var(--app-shadow-dialog);
  border-radius: var(--radius-dialog);
  outline: none;
}
.modal-header, .modal-footer { border-color: var(--ui-border); }
.modal-title { color: var(--ui-text-highlighted); }
.modal-body { overscroll-behavior: contain; }
.modal-close { border-radius: var(--radius-control); color: var(--ui-text-muted); }
.modal-close:hover { background: var(--ui-bg-elevated); color: var(--ui-text-highlighted); }
.modal-close:focus-visible { outline: 2px solid var(--ui-primary); }
.modal-headerless .modal-content { max-width: 672px; overflow: hidden; }
.modal-headerless .modal-body { padding: 0; }

.signal-dialog-enter-active, .signal-dialog-leave-active {
  transition: background-color 200ms var(--motion-ease-out);
}
.signal-dialog-enter-from, .signal-dialog-leave-to { background-color: transparent; }
.signal-dialog-enter-active .modal-content { animation: scale-in 200ms var(--motion-ease-out); }
.signal-dialog-leave-active .modal-content { animation: scale-out 200ms var(--motion-ease-out); }
@keyframes scale-in { from { opacity: 0; transform: scale(.95); } }
@keyframes scale-out { to { opacity: 0; transform: scale(.95); } }

@media (pointer: coarse) {
  .modal-close { min-height: 44px; min-width: 44px; }
}
@media (width < 640px) {
  .modal-overlay:not(.modal-headerless) { align-items: end; padding: 0; }
  .modal-overlay:not(.modal-headerless) .modal-content {
    max-width: none;
    max-height: 95dvh;
    padding-bottom: env(safe-area-inset-bottom);
    border-radius: var(--radius-dialog) var(--radius-dialog) 0 0;
  }
  /* Keep the overlay mounted throughout the slide; the veil fades for 200ms. */
  .signal-dialog-enter-active:not(.modal-headerless),
  .signal-dialog-leave-active:not(.modal-headerless) {
    transition: none;
    animation: sheet-veil 500ms linear;
  }
  .signal-dialog-enter-active:not(.modal-headerless) .modal-content,
  .signal-dialog-leave-active:not(.modal-headerless) .modal-content {
    animation: drawer-up 500ms var(--motion-ease-drawer);
  }
  .signal-dialog-leave-active:not(.modal-headerless) { animation-direction: reverse; }
  .signal-dialog-leave-active:not(.modal-headerless) .modal-content { animation-name: drawer-down; }
  @keyframes sheet-veil { from { background-color: transparent; } 40%, to { background-color: var(--veil); } }
  @keyframes drawer-up { from { transform: translateY(100%); } }
  @keyframes drawer-down { to { transform: translateY(100%); } }
}
@media (prefers-reduced-motion: reduce) {
  .modal-overlay, .modal-overlay .modal-content { transition: none !important; animation: none !important; }
}
</style>
