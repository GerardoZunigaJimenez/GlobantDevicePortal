import assert from 'node:assert/strict'
import test from 'node:test'
import { addMonths, isValidCalendarDate, isValidMonth, monthFromDate, monthLabel } from '../src/dates/calendar-date.ts'

test('calendar month validation rejects malformed and year-zero values', () => {
  assert.equal(isValidMonth('2026-10'), true)
  assert.equal(isValidMonth('2026-13'), false)
  assert.equal(isValidMonth('2026-4'), false)
  assert.equal(isValidMonth('0000-01'), false)
})

test('calendar dates are validated as plain civil-date strings', () => {
  assert.equal(isValidCalendarDate('2024-02-29'), true)
  assert.equal(isValidCalendarDate('2026-02-29'), false)
  assert.equal(isValidCalendarDate('2026-10-21'), true)
  assert.equal(monthFromDate('2026-10-21'), '2026-10')
})

test('month arithmetic crosses year and leap-month boundaries', () => {
  assert.equal(addMonths('2026-12', 1), '2027-01')
  assert.equal(addMonths('2027-01', -1), '2026-12')
  assert.equal(addMonths('2024-02', -2), '2023-12')
  assert.equal(monthLabel('2026-10'), 'October 2026')
  assert.throws(() => addMonths('0001-01', -1), RangeError)
})