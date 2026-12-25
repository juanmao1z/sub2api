import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import './collaboration.css'

const labels = {
  loading: ['加载中…', 'Loading…'], retry: ['重试', 'Retry'], failed: ['操作失败', 'Request failed'],
  saved: ['已保存', 'Saved'], save: ['保存', 'Save'], cancel: ['取消', 'Cancel'],
  refresh: ['刷新', 'Refresh'], search: ['搜索', 'Search'], filter: ['筛选', 'Filter'],
  previous: ['上一页', 'Previous'], next: ['下一页', 'Next'], all: ['全部', 'All'],
  total: ['总计', 'Total'], empty: ['暂无记录', 'No records found'], status: ['状态', 'Status'],
  remove: ['移除', 'Remove'], manage: ['管理', 'Manage'], back: ['返回列表', 'Back to list'],
  admin: ['管理员', 'Admin'], user: ['用户', 'User'], system: ['系统', 'System'], userID: ['用户 ID', 'User ID'],
  balance: ['余额', 'Balance'], created: ['创建时间', 'Created'], time: ['时间', 'Time'],
  tickets: ['工单', 'Tickets'], newTicket: ['发起工单', 'New ticket'], subject: ['主题（选填）', 'Subject (optional)'],
  findTicket: ['搜索主题、内容、用户或邮箱', 'Search subject, content, user or email'],
  unread: ['未读', 'Unread'], ongoing: ['未关闭', 'Not closed'], closed: ['已关闭', 'Closed'],
  open: ['待处理', 'Open'], waiting_user: ['待用户回复', 'Waiting for user'], in_progress: ['处理中', 'In progress'],
  resolved: ['已解决', 'Resolved'], category: ['分类', 'Category'], priority: ['优先级', 'Priority'],
  urgent: ['紧急', 'Urgent'], high: ['高', 'High'], normal: ['普通', 'Normal'], low: ['低', 'Low'],
  billing: ['账单', 'Billing'], api: ['API', 'API'], account: ['账户', 'Account'], other: ['其他', 'Other'],
  assigned: ['负责人', 'Assignee'], agentID: ['管理员 ID', 'Admin ID'], unassigned: ['未分配', 'Unassigned'],
  pickTicket: ['选择工单查看对话', 'Select a ticket to view the conversation'],
  contact: ['联系方式', 'Contact'], order: ['订单', 'Order'], requester: ['用户详情', 'Requester details'],
  todayCost: ['今日消费', 'Spent today'], recharge: ['近 14 天充值', 'Top-ups in 14 days'],
  older: ['加载更早消息', 'Load earlier messages'], message: ['消息内容', 'Message'], reply: ['回复', 'Reply'],
  send: ['发送', 'Send'], sent: ['已发送', 'Sent'], addImage: ['添加图片', 'Add images'],
  imageHint: ['限 4 张，每张 ≤ 5 MiB，支持 PNG、JPEG、GIF、WebP', 'Up to 4 images, 5 MiB each: PNG, JPEG, GIF or WebP'],
  reopen: ['重新打开', 'Reopen'], teams: ['团队', 'Teams'], team: ['团队名称', 'Team name'],
  findTeam: ['搜索团队 ID、名称、所有者或邮箱', 'Search team ID, name, owner or email'],
  includeDeleted: ['含已解散团队', 'Include dissolved teams'], memberships: ['用户所属团队', 'Teams by user'],
  active: ['正常', 'Active'], disabled: ['已禁用', 'Disabled'], suspended: ['已暂停', 'Suspended'], dissolved: ['已解散', 'Dissolved'],
  owner: ['所有者', 'Owner'], member: ['成员', 'Member'], members: ['成员', 'Members'], keys: ['密钥', 'Keys'],
  quota: ['已用 / 限额', 'Used / limit'], role: ['角色', 'Role'], joined: ['加入时间', 'Joined'],
  usage: ['用量', 'Usage'], requests: ['请求数', 'Requests'], cost: ['实际费用', 'Actual cost'], model: ['模型', 'Model'],
  tokens: ['输入 / 输出', 'Input / output'], cache: ['缓存', 'Cache'], start: ['开始日期', 'Start date'], end: ['结束日期', 'End date'],
  ledger: ['钱包流水', 'Wallet ledger'], actor: ['操作人', 'Operator'], action: ['类型', 'Type'], change: ['变动', 'Change'],
  deposit: ['转入', 'Deposit'], withdraw: ['转出', 'Withdrawal'], admin_adjust: ['管理员调整', 'Admin adjustment'],
  dissolve_refund: ['解散退款', 'Dissolution refund'], after: ['变动后余额', 'Resulting balance'], note: ['备注', 'Note'],
  settings: ['设置', 'Settings'], description: ['描述', 'Description'], maxMembers: ['成员上限', 'Member limit'],
  maxKeys: ['密钥上限', 'Key limit'], daily: ['今日消费', 'Today'], monthly: ['本月消费', 'This month'],
  dailyLimit: ['每日限额 (USD)', 'Daily limit (USD)'], monthlyLimit: ['每月限额 (USD)', 'Monthly limit (USD)'],
  unlimited: ['不限', 'Unlimited'], allowKeys: ['允许成员创建密钥', 'Allow members to create keys'], frozen: ['冻结余额', 'Frozen'],
  adjust: ['调整余额', 'Adjust balance'], amount: ['调整金额（正数增加，负数扣减，USD）', 'Amount (positive to credit, negative to debit, USD)'],
  changeStatus: ['更改状态', 'Change status'], confirmRemove: ['确认移除该成员？', 'Remove this member?'],
  dissolve: ['解散团队', 'Dissolve team'], confirmName: ['输入团队名称确认解散。此操作不可撤销，剩余余额将退还给所有者。', 'Type the team name to confirm. This is permanent. The remaining balance will be refunded to the owner.']
} as const

export function useCollaboration() {
  const { locale } = useI18n()
  const app = useAppStore()
  const labelFor = (key: keyof typeof labels) => labels[key]?.[locale.value.startsWith('zh') ? 0 : 1] ?? key
  const errorText = (cause: unknown) => extractApiErrorMessage(cause, labelFor('failed'))
  const report = (cause: unknown) => app.showError(errorText(cause))
  const date = (value: string) => value ? new Date(value).toLocaleString(locale.value, { dateStyle: 'short', timeStyle: 'short' }) : '—'
  return { labelFor, app, errorText, report, date }
}

export const money = (value: number) => value.toLocaleString('en-US', { style: 'currency', currency: 'USD', maximumFractionDigits: 8 })
export const requestID = () => crypto.randomUUID?.() ?? crypto.getRandomValues(new Uint32Array(4)).join('-')
