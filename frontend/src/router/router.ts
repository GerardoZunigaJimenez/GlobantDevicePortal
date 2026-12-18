import { isValidMonth } from '../dates/calendar-date.ts'

export interface CalendarRoute {
  participantId: string
  month: string
}

export interface RouteResolution {
  route: CalendarRoute | null
  canonicalPath: string | null
}

export function routePath(route: CalendarRoute): string {
  return `/participants/${encodeURIComponent(route.participantId)}?month=${encodeURIComponent(route.month)}`
}

export function resolveRoute(pathname: string, search: string, fallbackMonth: string): RouteResolution {
  const queryMonth = new URLSearchParams(search).get('month')
  const month = isValidMonth(queryMonth) ? queryMonth : fallbackMonth

  if (pathname === '/' || pathname === '') {
    const route = { participantId: 'A1001', month }
    return { route, canonicalPath: routePath(route) }
  }

  const match = /^\/participants\/([^/]+)\/?$/.exec(pathname)
  if (!match) return { route: null, canonicalPath: null }

  let participantId: string
  try {
    participantId = decodeURIComponent(match[1]).trim()
  } catch {
    return { route: null, canonicalPath: null }
  }

  if (!participantId) return { route: null, canonicalPath: null }

  const route = { participantId, month }
  return { route, canonicalPath: routePath(route) }
}

export function startRouter(
  onRoute: (route: CalendarRoute | null) => void,
  fallbackMonth: string,
) {
  const handleLocationChange = () => {
    const { pathname, search } = window.location
    const resolution = resolveRoute(pathname, search, fallbackMonth)

    if (resolution.canonicalPath && `${pathname}${search}` !== resolution.canonicalPath) {
      window.history.replaceState(null, '', resolution.canonicalPath)
    }

    onRoute(resolution.route)
  }

  window.addEventListener('popstate', handleLocationChange)
  handleLocationChange()

  return {
    navigate(route: CalendarRoute) {
      window.history.pushState(null, '', routePath(route))
      handleLocationChange()
    },
    stop() {
      window.removeEventListener('popstate', handleLocationChange)
    },
  }
}