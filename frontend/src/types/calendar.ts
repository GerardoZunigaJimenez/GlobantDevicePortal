export type DayState = 'MET' | 'UNMET' | 'NO_ACTIVITY' | 'WAITING_TO_SYNC' | 'FUTURE'

export interface CalendarWear {
  hours: number
  met: boolean
}

export interface CalendarSync {
  count: number
  met: boolean
}

export interface CalendarDay {
  date: string
  state: DayState
  wear: CalendarWear
  sync: CalendarSync
}

export interface ParticipantCalendar {
  participantId: string
  site: string
  month: string
  days: CalendarDay[]
}