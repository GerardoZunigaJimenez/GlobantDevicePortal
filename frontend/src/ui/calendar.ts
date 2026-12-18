import { monthLabel } from '../dates/calendar-date'
import type { CalendarDay, DayState, ParticipantCalendar } from '../types/calendar'

const dayStateLabels: Record<DayState, string> = {
  MET: 'Met',
  UNMET: 'Unmet',
  NO_ACTIVITY: 'No watch activity',
  WAITING_TO_SYNC: 'Waiting to sync',
  FUTURE: 'Future',
}

function createIndicator(label: string, met: boolean, value: string): HTMLDivElement {
  const indicator = document.createElement('div')
  indicator.className = `day-indicator ${met ? 'met' : 'unmet'}`

  const symbol = document.createElement('span')
  symbol.className = 'indicator-symbol'
  symbol.setAttribute('aria-hidden', 'true')
  symbol.textContent = met ? '✓' : '!'

  const name = document.createElement('span')
  name.className = 'indicator-name'
  name.textContent = label

  const status = document.createElement('span')
  status.className = 'indicator-status'
  status.textContent = met ? 'Met' : 'Unmet'

  const amount = document.createElement('span')
  amount.className = 'indicator-value'
  amount.textContent = value

  indicator.append(symbol, name, status, amount)
  return indicator
}

function dayStateLabel(day: CalendarDay): string {
  return dayStateLabels[day.state]
}

function createDayCell(day: CalendarDay, calendar: ParticipantCalendar, asOf: string): HTMLDivElement {
  const outsideMonth = day.date.slice(0, 7) !== calendar.month
  const isToday = day.date === asOf
  const stateClass = day.state.toLowerCase().replaceAll('_', '-')
  const cell = document.createElement('div')
  cell.className = [
    'day-cell',
    `state-${stateClass}`,
    outsideMonth ? 'outside-month' : '',
    isToday ? 'today' : '',
  ].filter(Boolean).join(' ')
  cell.setAttribute('role', 'gridcell')

  const monthContext = monthLabel(calendar.month)
  const dateMonthContext = monthLabel(day.date.slice(0, 7))
  const wearStatus = day.wear.met ? 'Met' : 'Unmet'
  const syncStatus = day.sync.met ? 'Met' : 'Unmet'
  const locationDescription = outsideMonth
    ? `outside the active ${monthContext} month, in ${dateMonthContext}`
    : `in the active ${monthContext} month`
  const todayDescription = isToday ? 'Today. ' : 'Not today. '
  cell.setAttribute(
    'aria-label',
    `${day.date}, ${locationDescription}. ${todayDescription}Day state: ${dayStateLabel(day)}. ` +
      `Wear: ${wearStatus}, ${day.wear.hours} hours. Sync: ${syncStatus}, ${day.sync.count} syncs.`,
  )

  const numberRow = document.createElement('div')
  numberRow.className = 'day-number-row'
  const number = document.createElement('span')
  number.className = 'day-number'
  number.textContent = String(Number(day.date.slice(8, 10)))
  numberRow.append(number)

  const indicators = document.createElement('div')
  indicators.className = 'day-indicators'
  indicators.append(
    createIndicator('Wear', day.wear.met, `${day.wear.hours} h`),
    createIndicator('Sync', day.sync.met, `${day.sync.count} ${day.sync.count === 1 ? 'sync' : 'syncs'}`),
  )

  const state = document.createElement('span')
  state.className = 'day-state'
  state.textContent = dayStateLabel(day)

  cell.append(numberRow, indicators, state)
  return cell
}

export function renderCalendar(container: HTMLElement, calendar: ParticipantCalendar, asOf: string) {
  const weeks: HTMLDivElement[] = []

  for (let index = 0; index < calendar.days.length; index += 7) {
    const week = document.createElement('div')
    week.className = 'calendar-week'
    week.setAttribute('role', 'row')

    for (const day of calendar.days.slice(index, index + 7)) {
      week.append(createDayCell(day, calendar, asOf))
    }

    weeks.push(week)
  }

  container.replaceChildren(...weeks)
}