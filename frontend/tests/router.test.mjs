import assert from 'node:assert/strict'
import test from 'node:test'
import { resolveRoute, routePath } from '../src/router/router.ts'

test('root redirects to the default participant and preserves a valid month', () => {
  assert.deepEqual(resolveRoute('/', '?month=2026-09', '2026-10'), {
    route: { participantId: 'A1001', month: '2026-09' },
    canonicalPath: '/participants/A1001?month=2026-09',
  })
})

test('missing or malformed month normalizes to the configured reference month', () => {
  assert.deepEqual(resolveRoute('/participants/A1002', '?month=2026-4', '2026-10'), {
    route: { participantId: 'A1002', month: '2026-10' },
    canonicalPath: '/participants/A1002?month=2026-10',
  })
})

test('participant IDs are URL-decoded and encoded as one route segment', () => {
  assert.deepEqual(resolveRoute('/participants/A%201001', '?month=2026-10', '2026-09'), {
    route: { participantId: 'A 1001', month: '2026-10' },
    canonicalPath: '/participants/A%201001?month=2026-10',
  })
  assert.equal(routePath({ participantId: 'A 1001', month: '2026-10' }), '/participants/A%201001?month=2026-10')
})

test('unknown paths and malformed encoded participant IDs do not resolve to a calendar', () => {
  assert.equal(resolveRoute('/unknown', '', '2026-10').route, null)
  assert.equal(resolveRoute('/participants/%E0%A4%A', '', '2026-10').route, null)
})