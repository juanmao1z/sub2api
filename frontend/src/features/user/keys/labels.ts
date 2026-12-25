import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

export function useKeyLabels() {
  const { locale } = useI18n()
  return computed(() => locale?.value.startsWith('zh') ? {
    desktop: 'Agent 接入', mobile: '手机接入', security: '安全', rotation: '轮换密钥', pending: '待轮换',
    ack: '确认风险并暂缓', ackHint: '暂缓轮换会保留当前密钥及其访问权限，确认继续？',
    twoFactor: '开启两步验证', twoFactorTip: '为账号增加一层保护，降低 API 密钥泄露风险。', setup: '去设置', dismiss: '关闭提示',
    addIP: '添加当前 IP', overview: '近 24 小时', active: '启用', unavailable: '暂时无法获取数据，请刷新重试。',
    block: '屏蔽数据中心 IP', blockHint: '启用此偏好可能影响从云服务器发起的调用。确认继续？', blocked: '已保存屏蔽偏好',
    rotateHint: '轮换后原密钥将立即失效，需更新所有使用它的客户端及加密备份。确认轮换以下密钥？',
    limit: '单次最多轮换 100 个密钥', success: '成功', failure: '失败', operationError: '操作失败，请检查后重试。',
    backup: '加密备份', unlock: '读取备份', remove: '删除备份', password: '账号密码',
    backupHint: '使用账号密码在本地加密当前密钥，保存时会覆盖已有备份。更改密码或轮换密钥后，请重新备份。',
    unlockHint: '输入账号密码验证身份并在本地解密备份。', removeHint: '仅删除已加密的备份，当前密钥仍可使用。',
    invalid: '账号密码不正确或备份无法解密。', notFound: '尚未保存备份。', stale: '备份与当前密钥不一致，请重新备份。',
    saved: '备份已保存', deleted: '备份已删除', copy: '复制', week: '近 7 天', requests: '请求', actual: '实际消费',
    unsupported: '此操作需要浏览器支持 Web Crypto 和安全连接。', teams: '团队密钥', manageTeams: '管理团队',
  } : {
    desktop: 'Agent setup', mobile: 'Mobile setup', security: 'Security', rotation: 'Rotate keys', pending: 'Pending rotation',
    ack: 'Acknowledge & defer', ackHint: 'Deferring rotation keeps existing keys and access active. Continue?',
    twoFactor: 'Enable two-factor authentication', twoFactorTip: 'Add another sign-in check to protect your API keys.', setup: 'Set up', dismiss: 'Dismiss',
    addIP: 'Add my IP', overview: 'Last 24h', active: 'Active', unavailable: 'Data unavailable. Refresh to retry.',
    block: 'Block data center IPs', blockHint: 'This preference may affect requests from cloud servers. Continue?', blocked: 'Blocking preference saved',
    rotateHint: 'Old keys will stop working immediately. Update all clients and encrypted backups afterwards. Rotate these keys?',
    limit: 'Rotate up to 100 keys at once', success: 'Succeeded', failure: 'Failed', operationError: 'Operation failed. Check your settings and try again.',
    backup: 'Encrypted backup', unlock: 'Read backup', remove: 'Delete backup', password: 'Account password',
    backupHint: 'Encrypt the current key locally with your account password and replace any existing backup. Back up again after changing your password or rotating the key.',
    unlockHint: 'Verify your account password and decrypt your backup locally.', removeHint: 'Only the encrypted backup will be deleted. The key will remain active.',
    invalid: 'Incorrect account password or unreadable backup.', notFound: 'No backup found.', stale: 'This backup does not match the current key. Back up again.',
    saved: 'Backup saved', deleted: 'Backup deleted', copy: 'Copy', week: 'Last 7 days', requests: 'Requests', actual: 'Actual cost',
    unsupported: 'This action requires Web Crypto and a secure connection.', teams: 'Team keys', manageTeams: 'Manage teams',
  })
}
