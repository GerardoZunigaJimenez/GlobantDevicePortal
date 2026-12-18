const MONTH_PATTERN = /^(\d{4})-(0[1-9]|1[0-2])$/

export function isValidMonth(value: string | null | undefined): value is string {
  if (!value) return false
  const match = MONTH_PATTERN.exec(value)
  return match !== null && Number(match[1]) > 0
}

export function isValidCalendarDate(value: string | null | undefined): value is string {
  if (!value || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return false

  const [yearText, monthText, dayText] = value.split('-')
  const year = Number(yearText)
  const month = Number(monthText)
  const day = Number(dayText)

  if (year < 1 || month < 1 || month > 12 || day < 1) return false
  const leapYear = year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0)
  const daysInMonth = [31, leapYear ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31]
  return day <= daysInMonth[month - 1]
}

export function monthFromDate(date: string): string {
  if (!isValidCalendarDate(date)) {
    throw new RangeError(`Invalid calendar date: ${date}`)
  }
  return date.slice(0, 7)
}

export function addMonths(month: string, offset: number): string {
  if (!isValidMonth(month) || !Number.isInteger(offset)) {
    throw new RangeError(`Invalid month or offset: ${month}, ${offset}`)
  }

  const [yearText, monthText] = month.split('-')
  const absoluteMonth = Number(yearText) * 12 + Number(monthText) - 1 + offset
  const year = Math.floor(absoluteMonth / 12)
  const monthIndex = absoluteMonth % 12

  if (year < 1 || year > 9999) {
    throw new RangeError(`Month is outside the supported range: ${month}`)
  }

  return `${String(year).padStart(4, '0')}-${String(monthIndex + 1).padStart(2, '0')}`
}

export function monthLabel(month: string): string {
  if (!isValidMonth(month)) {
    throw new RangeError(`Invalid calendar month: ${month}`)
  }

  const [year, monthNumber] = month.split('-')
  const monthNames = [
    'January', 'February', 'March', 'April', 'May', 'June',
    'July', 'August', 'September', 'October', 'November', 'December',
  ]
  return `${monthNames[Number(monthNumber) - 1]} ${year}`
}