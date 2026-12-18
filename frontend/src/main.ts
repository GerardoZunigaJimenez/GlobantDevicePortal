import './style.css'
import { fetchCalendar, CalendarApiError } from './api/calendar'
import { AS_OF } from './config'
import { addMonths, monthFromDate, monthLabel } from './dates/calendar-date'
import { startRouter, type CalendarRoute } from './router/router'
import { renderCalendar } from './ui/calendar'
import type { ParticipantCalendar } from './types/calendar'

const app = document.querySelector<HTMLDivElement>('#app')

if (!app) {
  throw new Error('Application root #app was not found')
}

app.innerHTML = `
  <header class="participant-banner">
    <div class="participant-identity">
      <span class="back-mark" aria-hidden="true">←</span>
      <div>
        <h1 id="participant-title">Participant</h1>
        <p id="participant-site">Loading participant details</p>
      </div>
    </div>
    <form id="participant-form" class="participant-switcher">
      <label for="participant-input">Switch participant</label>
      <div class="switcher-controls">
        <input id="participant-input" name="participantId" type="text" autocomplete="off" required>
        <button type="submit">Go</button>
      </div>
    </form>
  </header>

  <main class="calendar-page">
    <section class="calendar-toolbar" aria-label="Calendar navigation">
      <button id="previous-month" class="month-button" type="button" aria-label="Previous month">‹</button>
      <h2 id="month-heading" aria-live="polite"></h2>
      <button id="next-month" class="month-button" type="button" aria-label="Next month">›</button>
    </section>

    <section class="legend" aria-label="Calendar legend">
      <h2 class="legend-title">Legend</h2>
      <p class="legend-item"><span class="legend-symbol wear-symbol" aria-hidden="true">◉</span>Watch wear</p>
      <p class="legend-item"><span class="legend-symbol sync-symbol" aria-hidden="true">↻</span>Watch sync</p>
      <p class="legend-item"><span class="legend-symbol met-symbol" aria-hidden="true">✓</span>Met</p>
      <p class="legend-item"><span class="legend-symbol unmet-symbol" aria-hidden="true">!</span>Unmet</p>
      <p class="legend-item"><span class="state-key no-activity-key">No watch activity</span></p>
      <p class="legend-item"><span class="state-key waiting-key">Waiting to sync</span></p>
      <p class="legend-item"><span class="state-key future-key">Future day</span></p>
    </section>

    <p id="calendar-message" class="calendar-message" role="status" aria-live="polite"></p>
    <div class="calendar-scroll" aria-busy="false">
      <div class="calendar-grid" role="grid" aria-label="Participant calendar">
        <div class="weekday-row" role="row">
          <div role="columnheader">Sunday</div>
          <div role="columnheader">Monday</div>
          <div role="columnheader">Tuesday</div>
          <div role="columnheader">Wednesday</div>
          <div role="columnheader">Thursday</div>
          <div role="columnheader">Friday</div>
          <div role="columnheader">Saturday</div>
        </div>
        <div id="calendar-days" class="calendar-days" role="rowgroup"></div>
      </div>
    </div>
  </main>
`

const participantTitle = app.querySelector<HTMLHeadingElement>('#participant-title')!
const participantSite = app.querySelector<HTMLParagraphElement>('#participant-site')!
const participantForm = app.querySelector<HTMLFormElement>('#participant-form')!
const participantInput = app.querySelector<HTMLInputElement>('#participant-input')!
const monthHeading = app.querySelector<HTMLHeadingElement>('#month-heading')!
const previousMonthButton = app.querySelector<HTMLButtonElement>('#previous-month')!
const nextMonthButton = app.querySelector<HTMLButtonElement>('#next-month')!
const calendarMessage = app.querySelector<HTMLParagraphElement>('#calendar-message')!
const calendarScroll = app.querySelector<HTMLDivElement>('.calendar-scroll')!
const calendarDays = app.querySelector<HTMLDivElement>('#calendar-days')!
const referenceMonth = monthFromDate(AS_OF)

let activeRoute: CalendarRoute | null = null
let activeController: AbortController | null = null
let requestVersion = 0

function showMessage(message: string, kind: 'loading' | 'empty' | 'error' | 'not-found' | 'not-found-route' | null) {
  calendarMessage.textContent = message
  calendarMessage.className = kind ? `calendar-message ${kind}` : 'calendar-message'
  calendarMessage.hidden = kind === null
  calendarScroll.hidden = kind !== null
}

function updateHeader(route: CalendarRoute) {
  participantTitle.textContent = `Participant ${route.participantId}`
  participantSite.textContent = 'Loading participant details'
  participantInput.value = route.participantId
  monthHeading.textContent = monthLabel(route.month)
  previousMonthButton.disabled = false
  nextMonthButton.disabled = route.month >= referenceMonth
  calendarDays.replaceChildren()
}

function renderError(error: unknown, version: number) {
  if (version !== requestVersion) return

  if (error instanceof CalendarApiError && error.status === 404) {
    participantSite.textContent = ''
    showMessage('Participant not found. Check the participant ID and try again.', 'not-found')
    return
  }

  const detail = error instanceof Error ? error.message : 'An unexpected error occurred.'
  const status = error instanceof CalendarApiError && error.status !== null
    ? ` (${error.status})`
    : ''
  showMessage(`Could not load this calendar${status}. ${detail}`, 'error')
}

async function loadCalendar(route: CalendarRoute) {
  activeController?.abort()
  const controller = new AbortController()
  activeController = controller
  const version = ++requestVersion

  updateHeader(route)
  showMessage('Loading calendar…', 'loading')
  calendarScroll.setAttribute('aria-busy', 'true')

  try {
    const response: ParticipantCalendar = await fetchCalendar(route.participantId, route.month, controller.signal)
    if (version !== requestVersion || controller.signal.aborted) return

    if (response.participantId !== route.participantId || response.month !== route.month) {
      throw new Error('The server returned a calendar for a different participant or month.')
    }

    participantTitle.textContent = `Participant ${response.participantId}`
    participantSite.textContent = `Site: ${response.site}`
    calendarScroll.setAttribute('aria-busy', 'false')

    if (response.days.length === 0) {
      showMessage('No calendar data is available for this month.', 'empty')
      return
    }

    renderCalendar(calendarDays, response, AS_OF)
    showMessage('', null)
  } catch (error) {
    if (controller.signal.aborted || version !== requestVersion) return
    calendarScroll.setAttribute('aria-busy', 'false')
    renderError(error, version)
  }
}

const router = startRouter((route) => {
  activeRoute = route
  if (!route) {
    activeController?.abort()
    requestVersion += 1
    participantTitle.textContent = 'Page not found'
    participantSite.textContent = ''
    monthHeading.textContent = ''
    nextMonthButton.disabled = true
    previousMonthButton.disabled = true
    showMessage('This page does not match a participant calendar.', 'not-found-route')
    return
  }

  void loadCalendar(route)
}, referenceMonth)

participantForm.addEventListener('submit', (event) => {
  event.preventDefault()
  const participantId = participantInput.value.trim()
  if (!participantId || !activeRoute) return
  router.navigate({ participantId, month: activeRoute.month })
})

previousMonthButton.addEventListener('click', () => {
  if (!activeRoute) return
  router.navigate({ ...activeRoute, month: addMonths(activeRoute.month, -1) })
})

nextMonthButton.addEventListener('click', () => {
  if (!activeRoute || nextMonthButton.disabled) return
  const nextMonth = addMonths(activeRoute.month, 1)
  if (nextMonth <= referenceMonth) {
    router.navigate({ ...activeRoute, month: nextMonth })
  }
})
