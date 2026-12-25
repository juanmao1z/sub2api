<template>
  <div v-if="mobileCards && !loading && orders.length" class="payment-order-cards grid gap-3 md:hidden">
    <article v-for="order in orders" :key="order.id" class="card grid min-w-0 gap-4 p-4 text-sm tabular-nums">
      <header class="flex flex-wrap items-center justify-between gap-2">
        <span class="font-mono font-medium">#{{ order.id }}</span>
        <OrderStatusBadge :status="order.status" />
      </header>
      <dl class="grid gap-2">
        <div><dt>{{ t('payment.orders.orderNo') }}</dt><dd class="select-all font-mono text-xs">{{ order.out_trade_no }}</dd></div>
        <div><dt>{{ t('payment.orders.paymentMethod') }}</dt><dd>{{ t('payment.methods.' + order.payment_type, order.payment_type) }}</dd></div>
        <div><dt>{{ t('payment.orders.payAmount') }}</dt><dd class="font-semibold">{{ paymentAmountSymbol(order) }}{{ order.pay_amount.toFixed(2) }}</dd></div>
        <div v-if="order.fee_rate > 0"><dt>{{ t('payment.orders.fee') }}</dt><dd>{{ order.fee_rate }}%</dd></div>
        <div><dt>{{ t('payment.orders.creditedAmount') }}</dt><dd>{{ creditedAmountSymbol }}{{ order.amount.toFixed(2) }}</dd></div>
        <div v-if="order.bonus_amount && order.bonus_amount > 0" class="text-[var(--ui-success)]">
          {{ t('payment.orders.bonusIncluded', { amount: creditedAmountSymbol + order.bonus_amount.toFixed(2) }) }}
        </div>
        <div><dt>{{ t('payment.orders.createdAt') }}</dt><dd>{{ formatDate(order.created_at) }}</dd></div>
      </dl>
      <footer class="flex justify-end"><slot name="actions" :row="order" /></footer>
    </article>
  </div>
  <div :class="{ 'hidden md:block': mobileCards && !loading && orders.length }" class="payment-order-table min-w-0">
    <DataTable :columns="columns" :data="orders" :loading="loading">
      <template #cell-id="{ value }">
        <span class="font-mono text-sm">#{{ value }}</span>
      </template>
      <template #cell-out_trade_no="{ value }">
        <span class="text-sm text-gray-900 dark:text-white">{{ value }}</span>
      </template>
      <template v-if="showUser" #cell-user_email="{ value, row }">
        <div class="text-sm">
          <span class="text-gray-900 dark:text-white">{{ value || row.user_name || '#' + row.user_id }}</span>
          <span v-if="row.user_notes" class="ml-1 text-xs text-gray-400">({{ row.user_notes }})</span>
        </div>
      </template>
      <template #cell-pay_amount="{ value, row }">
        <div class="text-sm">
          <span class="font-medium text-gray-900 dark:text-white">{{ paymentAmountSymbol(row) }}{{ value.toFixed(2) }}</span>
          <span v-if="row.fee_rate > 0" class="ml-1 text-xs text-gray-400" :title="t('payment.orders.fee') + ': ' + row.fee_rate + '%'">
            ({{ t('payment.orders.fee') }} {{ row.fee_rate }}%)
          </span>
          <div v-if="row.amount !== row.pay_amount || (row.bonus_amount ?? 0) > 0" class="text-xs text-gray-500">
            {{ t('payment.orders.creditedAmount') }}: {{ creditedAmountSymbol }}{{ row.amount.toFixed(2) }}
            <span v-if="(row.bonus_amount ?? 0) > 0" class="ml-1 text-amber-600 dark:text-amber-400">
              ({{ t('payment.orders.bonusIncluded', { amount: creditedAmountSymbol + (row.bonus_amount ?? 0).toFixed(2) }) }})
            </span>
          </div>
        </div>
      </template>
      <template #cell-payment_type="{ value }">
        <span class="text-sm text-gray-700 dark:text-gray-300">{{ t('payment.methods.' + value, value) }}</span>
      </template>
      <template #cell-status="{ value }">
        <OrderStatusBadge :status="value" />
      </template>
      <template #cell-created_at="{ value }">
        <span class="text-xs text-gray-500 dark:text-gray-400">{{ formatDate(value) }}</span>
      </template>
      <template #cell-actions="{ row }">
        <slot name="actions" :row="row" />
      </template>
    </DataTable>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PaymentOrder } from '@/types/payment'
import type { Column } from '@/components/common/types'
import DataTable from '@/components/common/DataTable.vue'
import OrderStatusBadge from '@/components/payment/OrderStatusBadge.vue'
import { currencySymbol } from '@/components/payment/currency'

const { t } = useI18n()

const props = defineProps<{
  orders: PaymentOrder[]
  loading: boolean
  showUser?: boolean
  mobileCards?: boolean
}>()

function formatDate(dateStr: string) { return new Date(dateStr).toLocaleString() }

const creditedAmountSymbol = currencySymbol('USD')

function paymentAmountSymbol(order: PaymentOrder): string {
  return currencySymbol(order.currency)
}

const columns = computed((): Column[] => {
  const cols: Column[] = [
    { key: 'id', label: t('payment.orders.orderId') },
    { key: 'out_trade_no', label: t('payment.orders.orderNo') },
  ]
  if (props.showUser) {
    cols.push({ key: 'user_email', label: t('payment.admin.colUser') })
  }
  cols.push(
    { key: 'pay_amount', label: t('payment.orders.payAmount') },
    { key: 'payment_type', label: t('payment.orders.paymentMethod') },
    { key: 'status', label: t('payment.orders.status') },
    { key: 'created_at', label: t('payment.orders.createdAt') },
    { key: 'actions', label: t('common.actions') },
  )
  return cols
})
</script>

<style scoped>
.payment-order-cards dl > div { display: flex; justify-content: space-between; gap: 12px; }
.payment-order-cards dt { color: var(--ui-text-muted); flex-shrink: 0; }
.payment-order-cards dd { text-align: right; overflow-wrap: anywhere; }
.payment-order-cards footer:has(> div:empty) { display: none; }
.payment-order-cards footer { border-top: 1px solid var(--ui-border); padding-top: 8px; }
</style>
