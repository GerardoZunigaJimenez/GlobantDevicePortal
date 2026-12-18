import type { ParticipantCalendar } from '../types/calendar'

export class CalendarApiError extends Error {
  readonly status: number | null

  constructor(status: number | null, message: string) {
    super(message)
    this.name = 'CalendarApiError'
    this.status = status
  }
}

export async function fetchCalendar(
  participantId: string,
  month: string,
  signal: AbortSignal,
  fetcher: typeof fetch = fetch,
): Promise<ParticipantCalendar> {
  const path = `/api/studies/alpha/participants/${encodeURIComponent(participantId)}/calendar?month=${encodeURIComponent(month)}`
  let response: Response

  try {
    response = await fetcher(path, {
      method: 'GET',
      headers: { Accept: 'application/json' },
      signal,
    })
  } catch (error) {
    if (signal.aborted) throw error
    const message = error instanceof Error ? error.message : 'Network request failed.'
    throw new CalendarApiError(null, message)
  }

  if (!response.ok) {
    const responseMessage = await response.text().catch(() => '')
    throw new CalendarApiError(
      response.status,
      responseMessage || response.statusText || 'The server rejected the request.',
    )
  }

  try {
    return await response.json() as ParticipantCalendar
  } catch (error) {
    const message = error instanceof Error ? error.message : 'The server returned invalid JSON.'
    throw new CalendarApiError(response.status, message)
  }
}