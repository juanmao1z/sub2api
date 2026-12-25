export type Text = [string, string]
export type Translate = (zh: string, en: string) => string
export type Values = Record<string, string | boolean | number | number[] | string[]>
export type Field = {
  key: string
  label: Text
  type: 'text' | 'email' | 'number' | 'decimal' | 'ids' | 'list' | 'secret' | 'switch' | 'select'
  initial: string | number | boolean
  required?: boolean
  min?: number
  max?: number
  options?: string[]
}
export type Action = {
  title: Text
  fields: Field[]
  submit: (data: Values) => Promise<unknown>
  warning?: Text
}
export type Cell = string | number | boolean | null | undefined
export type Row = { cells: Cell[]; actions?: Action[] }
export type Section = { title: Text; labels: Text[]; rows: Row[]; actions?: Action[] }
export type Page = { note: Text; sections: Section[] }
export type Items<T> = { items: T[] }

export const enabled: Text = ['启用', 'Enabled']
export const account: Text = ['账号 ID', 'Account ID']
export const name: Text = ['名称', 'Name']
export const state: Text = ['状态', 'Status']
export const threshold: Text = ['阈值', 'Threshold']
export const edit: Text = ['编辑', 'Edit']
export const unit: Text = ['单位', 'Unit']
export const remove: Text = ['删除', 'Delete']
export const platform: Text = ['平台', 'Platform']
export const created: Text = ['创建时间', 'Created']
export const alerts: Text = ['告警记录', 'Alerts']
export const revision: Text = ['版本', 'Revision']
export const separator: Text = ['多个值用英文逗号分隔', 'Separate values with commas']

export function text(key: string, label: Text, initial = '', required = true): Field {
  return { key, label, type: 'text', initial, required }
}
export function number(key: string, label: Text, initial?: number, min = 1, max = Number.MAX_SAFE_INTEGER): Field {
  return { key, label, type: 'number', initial: initial ?? '', required: true, min, max }
}
export function toggle(key: string, label: Text, initial = false): Field {
  return { key, label, type: 'switch', initial }
}
export function select(key: string, label: Text, options: string[], initial = options[0]): Field {
  return { key, label, type: 'select', options: options.includes(initial) ? options : [...options, initial], initial, required: true }
}
export function list(key: string, label: Text, values: (number | string)[] = [], ids = false, required = false): Field {
  return { key, label, type: ids ? 'ids' : 'list', initial: values?.join(', ') ?? '', required }
}
export function secret(key: string, label: Text, required = false): Field {
  return { key, label, type: 'secret', initial: '', required }
}
export function action(title: Text, fields: Field[], submit: Action['submit'], warning?: Text): Action {
  return { title, fields, submit, warning }
}
export function deletion(submit: Action['submit'], item: string | number): Action {
  return action(remove, [], submit, [`确认删除「${item}」？此操作无法撤销。`, `Delete “${item}”? This cannot be undone.`])
}
export function section(title: Text, labels: Text[], rows: Row[], ...actions: Action[]): Section {
  return { title, labels, rows, actions }
}
export function summary(title: Text, stats: [Text, Cell][], ...actions: Action[]): Section {
  return section(title, stats.map(([label]) => label), [{ cells: stats.map(([, value]) => value) }], ...actions)
}
export function segment(id: number | string): string {
  if (!id || /^\.{1,2}$/.test(String(id))) throw new Error('Invalid ID')
  return encodeURIComponent(id)
}
export function parse(field: Field, raw: string | number | boolean): Values[string] {
  if (field.type === 'switch') return raw === true
  const value = String(raw).trim()
  if (field.required && !value) throw new Error(field.key)
  if (field.type === 'number' || field.type === 'decimal') {
    const n = Number(value)
    if (!Number.isFinite(n) || (field.type === 'number' && !Number.isSafeInteger(n)) || n < (field.min ?? 0) || n > (field.max ?? Number.MAX_SAFE_INTEGER)) throw new Error(field.key)
    return n
  }
  if (field.type === 'ids' || field.type === 'list') {
    const values = value.split(/[,，]/).map(v => v.trim()).filter(Boolean)
    if (field.required && !values.length) throw new Error(field.key)
    if (field.type === 'ids') {
      if (values.some(v => !/^[1-9]\d*$/.test(v) || !Number.isSafeInteger(Number(v)))) throw new Error(field.key)
      return [...new Set(values.map(Number))]
    }
    return [...new Set(values)]
  }
  if (field.key === 'url' || field.key === 'site_url' || field.key === 'endpoint') {
    if (value && !/^https?:\/\//i.test(value)) throw new Error(field.key)
    if (value) {
      const u = new URL(value)
      if (u.password || u.username || (field.key !== 'url' && (u.search || u.hash))) throw new Error(field.key)
    }
  }
  return value
}
