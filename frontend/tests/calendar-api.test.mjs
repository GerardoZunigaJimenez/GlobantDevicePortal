import assert from 'node:assert/strict'
import test from 'node:test'
import { CalendarApiError, fetchCalendar } from '../src/api/calendar.ts'

const calendarResponse = {
  participantId: 'A1001',
  site: 'Site 1',
  month: '2026-10',
  days: [],
}

test('calendar API requests the relative endpoint and returns the strict response shape', async () => {
  const controller = new AbortController()
  let requestUrl = ''
  let requestOptions
  const fetcher = async (url, options) => {
    requestUrl = url
    requestOptions = options
    return new Response(JSON.stringify(calendarResponse), { status: 200 })
  }

  const response = await fetchCalendar('A 1001', '2026-10', controller.signal, fetcher)

  assert.equal(requestUrl, '/api/studies/alpha/participants/A%201001/calendar?month=2026-10')
  assert.equal(requestOptions.signal, controller.signal)
  assert.deepEqual(response, calendarResponse)
})

test('404 and server failures are reported with their HTTP status', async () => {
  for (const status of [404, 500]) {
    await assert.rejects(
      fetchCalendar('A1001', '2026-10', new AbortController().signal, async () => (
        new Response(JSON.stringify({ error: 'request failed' }), { status })
      )),
      (error) => error instanceof CalendarApiError && error.status === status,
    )
  }
})

test('network failures are classified and abort signals reach the in-flight fetch', async () => {
  await assert.rejects(
    fetchCalendar('A1001', '2026-10', new AbortController().signal, async () => {
      throw new TypeError('offline')
    }),
    (error) => error instanceof CalendarApiError && error.status === null,
  )

  const controller = new AbortController()
  const pendingRequest = fetchCalendar('A1001', '2026-10', controller.signal, (_url, options) => (
    new Promise((resolve, reject) => {
      options.signal.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')), { once: true })
    })
  ))
  controller.abort()

  await assert.rejects(pendingRequest, { name: 'AbortError' })
})