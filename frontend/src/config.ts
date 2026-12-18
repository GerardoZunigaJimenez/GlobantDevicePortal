import { isValidCalendarDate } from './dates/calendar-date'

const DEFAULT_AS_OF = '2026-10-21'
const configuredAsOf = import.meta.env.VITE_AS_OF

export const AS_OF = configuredAsOf && isValidCalendarDate(configuredAsOf)
  ? configuredAsOf
  : DEFAULT_AS_OF