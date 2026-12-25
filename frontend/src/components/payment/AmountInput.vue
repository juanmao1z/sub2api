<template>
  <div class="space-y-4">
    <fieldset v-if="filteredAmounts.length">
      <legend class="mb-3 text-sm font-medium">{{ t('payment.quickAmounts') }}</legend>
      <div class="preset-grid">
        <button
          v-for="amt in filteredAmounts"
          :key="amt"
          type="button"
          class="preset-amount"
          :aria-pressed="modelValue === amt"
          :data-testid="`quick-amount-${amt}`"
          @click="selectAmount(amt)"
        >
          <span>{{ symbol }}{{ amt }}</span>
          <span v-if="quoteFor(amt).percent > 0" class="bonus" data-testid="quick-amount-bonus-badge">{{ badgeText(amt) }}</span>
          <span v-if="showSecondLine" class="detail" data-testid="quick-amount-credited">{{ secondLine(amt) }}</span>
        </button>
      </div>
    </fieldset>
    <label class="block text-sm font-medium">
      {{ t('payment.customAmount') }}
      <span class="relative mt-2 block">
        <span class="absolute left-3 top-1/2 -translate-y-1/2 text-[var(--ui-text-muted)]">{{ symbol }}</span>
        <input
          type="text"
          inputmode="decimal"
          :value="customText"
          :placeholder="placeholderText"
          class="input w-full py-3 pl-12 pr-4 tabular-nums"
          @input="handleInput"
        />
      </span>
    </label>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RechargeBonusTier } from '@/types/payment'
import { formatRechargeBonusNumber, quoteRechargeBonus, type RechargeBonusMode } from '@/utils/rechargeBonus'
import { currencySymbol, formatPaymentAmount } from './currency'

const props = withDefaults(defineProps<{
  amounts?: number[]
  modelValue: number | null
  min?: number
  max?: number
  /** 充值优惠阶梯（按 min_amount 升序）；为空时不显示价签与第二行 */
  bonusTiers?: RechargeBonusTier[]
  /** 阶梯模式：bonus 赠金 / discount 折扣 */
  bonusMode?: RechargeBonusMode
  /** 充值倍率（1 支付币种 = multiplier USD），用于计算到账金额 */
  multiplier?: number
  /** 支付币种（折扣模式第二行实付金额的币种与精度） */
  currency?: string
}>(), {
  amounts: () => [5, 10, 20, 50, 100, 200, 300, 500],
  min: 0,
  max: 0,
  bonusTiers: () => [],
  bonusMode: 'bonus',
  multiplier: 1,
  currency: undefined,
})

const emit = defineEmits<{
  'update:modelValue': [value: number | null]
}>()

const { t } = useI18n()

const customText = ref('')
const symbol = computed(() => currencySymbol(props.currency || 'USD'))

// 0 = no limit
const filteredAmounts = computed(() =>
  props.amounts.filter((a) => (props.min <= 0 || a >= props.min) && (props.max <= 0 || a <= props.max))
)

const showSecondLine = computed(() => props.bonusTiers.length > 0)

function currencyDigits(): number {
  if (!props.currency) return 2
  try {
    return new Intl.NumberFormat(undefined, { style: 'currency', currency: props.currency }).resolvedOptions().maximumFractionDigits ?? 2
  } catch {
    return 2
  }
}

function quoteFor(amt: number) {
  return quoteRechargeBonus(props.bonusTiers, amt, {
    multiplier: props.multiplier,
    mode: props.bonusMode,
    currencyDigits: currencyDigits(),
  })
}

// 价签文案：赠金「+20%」，折扣「20% OFF」
function badgeText(amt: number): string {
  const percent = formatRechargeBonusNumber(quoteFor(amt).percent)
  return props.bonusMode === 'discount' ? `${percent}% OFF` : `+${percent}%`
}

function secondLine(amt: number): string {
  const quote = quoteFor(amt)
  if (props.bonusMode === 'discount') {
    return t('payment.rechargeBonus.payShort', { amount: formatPaymentAmount(quote.payBase, props.currency) })
  }
  return t('payment.rechargeBonus.creditedShort', { amount: '$' + quote.credited.toFixed(2) })
}

const placeholderText = computed(() => {
  if (props.min > 0 && props.max > 0) return `${props.min} - ${props.max}`
  if (props.min > 0) return `≥ ${props.min}`
  if (props.max > 0) return `≤ ${props.max}`
  return t('payment.enterAmount')
})

const AMOUNT_PATTERN = /^\d*(\.\d{0,2})?$/

function selectAmount(amt: number) {
  customText.value = String(amt)
  emit('update:modelValue', amt)
}

function handleInput(e: Event) {
  const input = e.target as HTMLInputElement
  const val = input.value
  if (!AMOUNT_PATTERN.test(val)) {
    input.value = customText.value
    return
  }
  customText.value = val
  if (val === '') {
    emit('update:modelValue', null)
    return
  }
  const num = parseFloat(val)
  if (!isNaN(num) && num > 0) {
    emit('update:modelValue', num)
  } else {
    emit('update:modelValue', null)
  }
}

watch(() => props.modelValue, (v) => {
  if (v !== null && String(v) !== customText.value) {
    customText.value = String(v)
  }
}, { immediate: true })
</script>

<style scoped>
.preset-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 100px), 1fr)); gap: 10px; }
.preset-amount {
  display: flex;
  flex-wrap: wrap;
  align-content: center;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: 12px 6px;
  min-height: 64px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: var(--ui-text-highlighted);
  border: 1px solid var(--ui-border);
  background: var(--ui-bg);
  border-radius: var(--radius-control);
  transition: border-color var(--motion-dur-fast), background var(--motion-dur-fast);
}
.preset-amount:hover { border-color: var(--ui-border-accented); background: var(--ui-bg-muted); }
.preset-amount[aria-pressed=true] {
  color: var(--ui-primary);
  background: var(--ui-bg-muted);
  border-color: currentColor;
  box-shadow: inset 0 0 0 1px currentColor;
}
.bonus { color: var(--ui-success); font-size: .6875rem; }
.detail { width: 100%; overflow-wrap: anywhere; font-size: .6875rem; font-weight: 400; color: var(--ui-text-muted); }
@media (min-width: 600px) { .preset-grid { grid-template-columns: repeat(4, minmax(0, 1fr)); } }
</style>
