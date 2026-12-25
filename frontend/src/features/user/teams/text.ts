import { useI18n } from 'vue-i18n'

const labels = {
  teams: ['我的团队', 'My teams'], team: ['团队', 'Team'], create: ['创建团队', 'Create team'],
  join: ['加入团队', 'Join team'], decline: ['拒绝', 'Decline'], invitations: ['邀请', 'Invitations'],
  invite: ['邀请成员', 'Invite member'], invited: ['邀请你加入', 'invited you to join'],
  login: ['登录后加入', 'Sign in to join'], open: ['进入团队', 'Open workspace'],
  invalid: ['此邀请已失效', 'This invitation is no longer valid'], unavailable: ['团队功能未开放', 'Teams are unavailable'],
  intro: ['与成员共享余额，管理 API 密钥和用量。', 'Share a balance, manage API keys and track usage together.'],
  none: ['你还没有加入团队', 'You haven’t joined a team yet'], empty: ['暂无记录', 'No records'],
  error: ['操作失败，请重试', 'Something went wrong. Please try again.'], done: ['操作成功', 'Changes saved'],
  loading: ['正在加载…', 'Loading…'], refresh: ['刷新', 'Refresh'], back: ['返回', 'Back'], save: ['保存', 'Save'],
  cancel: ['取消', 'Cancel'], confirm: ['确认', 'Confirm'], copy: ['复制', 'Copy'], close: ['完成', 'Done'],
  previous: ['上一页', 'Previous'], next: ['下一页', 'Next'], name: ['名称', 'Name'], description: ['简介', 'Description'],
  owner: ['所有者', 'Owner'], admin: ['管理员', 'Admin'], member: ['成员', 'Member'], role: ['角色', 'Role'],
  active: ['正常', 'Active'], suspended: ['暂停', 'Suspended'], disabled: ['停用', 'Disabled'], dissolved: ['已解散', 'Dissolved'],
  pending: ['待接受', 'Pending'], accepted: ['已接受', 'Accepted'], declined: ['已拒绝', 'Declined'],
  revoked: ['已撤销', 'Revoked'], expired: ['已过期', 'Expired'], revoke: ['撤销', 'Revoke'],
  members: ['团队成员', 'Members'], keys: ['API 密钥', 'API keys'], wallet: ['团队钱包', 'Wallet'],
  usage: ['用量', 'Usage'], settings: ['团队设置', 'Settings'], balance: ['团队余额', 'Team balance'], frozen: ['冻结余额', 'Frozen balance'],
  quota: ['额度（美元）', 'Quota (USD)'], noLimit: ['不限', 'Unlimited'], myQuota: ['我的已用额度', 'My usage'],
  maxMembers: ['成员上限', 'Max members'], maxKeys: ['密钥上限', 'Max API keys'],
  daily: ['今日消费', 'Today'], monthly: ['本月消费', 'This month'], dailyLimit: ['每日上限（美元）', 'Daily limit (USD)'],
  monthlyLimit: ['每月上限（美元）', 'Monthly limit (USD)'], allowKeys: ['允许成员创建密钥', 'Allow members to create API keys'],
  leave: ['退出团队', 'Leave team'], dissolve: ['解散团队', 'Dissolve team'], transfer: ['转让所有权', 'Transfer ownership'],
  destructive: ['此操作无法撤销，请确认。', 'This cannot be undone. Please confirm.'],
  actions: ['操作', 'Actions'], status: ['状态', 'Status'], edit: ['编辑', 'Edit'], remove: ['移除', 'Remove'],
  reset: ['重置用量', 'Reset usage'], direct: ['邮箱邀请', 'Email invitation'], link: ['邀请链接', 'Invitation link'],
  email: ['邮箱', 'Email'], uses: ['可用次数', 'Uses'], hours: ['有效期（小时）', 'Valid for (hours)'], expires: ['到期时间', 'Expires'],
  password: ['登录密码', 'Password'], totp: ['动态验证码', 'Authenticator code'], verify: ['身份验证', 'Verification'],
  deposit: ['转入团队', 'Deposit'], withdraw: ['转回个人余额', 'Withdraw'], admin_adjust: ['管理调整', 'Admin adjustment'],
  dissolve_refund: ['解散退款', 'Dissolution refund'], amount: ['金额（美元）', 'Amount (USD)'], note: ['备注', 'Note'],
  ledger: ['资金明细', 'Transactions'], personal: ['个人余额', 'Personal balance'], time: ['时间', 'Time'],
  usageLogs: ['用量记录', 'Usage logs'], usageByMember: ['按成员统计', 'Usage by member'], requests: ['请求次数', 'Requests'],
  input: ['输入', 'Input'], output: ['输出', 'Output'], cache: ['缓存', 'Cache'], model: ['模型', 'Model'],
  cost: ['实际消费', 'Actual cost'], standard: ['标准消费', 'Standard cost'], search: ['搜索', 'Search'], all: ['全部', 'All'],
  newKey: ['创建密钥', 'Create key'], group: ['分组', 'Group'], noGroup: ['未分组', 'No group'],
  delete: ['删除', 'Delete'], rotate: ['重置密钥', 'Rotate key'], inactive: ['停用', 'Inactive'],
  keyWarning: ['请立即复制并安全保存，此内容仅显示一次。', 'Copy and securely save this value now. It is shown only once.'],
  days: ['有效期（天）', 'Valid for (days)'],
  quotaHelp: ['额度为 0 表示不限', 'Set quota to 0 for unlimited use']
} as const

export type TeamLabel = keyof typeof labels
export function useTeamText() {
  const { locale } = useI18n()
  return (key: TeamLabel) => labels[key][locale.value.startsWith('zh') ? 0 : 1]
}
