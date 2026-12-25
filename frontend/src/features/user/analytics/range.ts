import { formatDateLocalInput } from '@/utils/format'

export interface PickerRange {
  startDate: string
  endDate: string
  preset: string | null
}

/** Calendar arithmetic keeps the same two local dates across DST changes. */
export function calendarRange(now = new Date()) {
  const yesterday = new Date(now)
  yesterday.setDate(now.getDate() - 1)
  return { start: formatDateLocalInput(yesterday), end: formatDateLocalInput(now) }
}

export function rangeGranularity(start: string, end: string): 'day' | 'hour' {
  // Date-only ISO strings are UTC midnights. The range is inclusive of both dates.
  return Date.parse(end) - Date.parse(start) <= 86_400_000 ? 'hour' : 'day'
}
