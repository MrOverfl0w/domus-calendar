import { describe, expect, it } from 'vitest'
import { groupTasksByTimeOfDay, toSlot } from './planning'

describe('planning utils', () => {
  it('toSlot returns singleton when value exists', () => {
    expect(toSlot('r1')).toEqual(['r1'])
    expect(toSlot('')).toEqual([])
  })

  it('groups tasks by period', () => {
    const grouped = groupTasksByTimeOfDay([
      { title: 'Make bed', timeOfDay: 'morning' },
      { title: 'Cook lunch', timeOfDay: 'afternoon' },
      { title: 'Dishes', timeOfDay: 'evening' }
    ])

    expect(grouped.morning).toHaveLength(1)
    expect(grouped.afternoon).toHaveLength(1)
    expect(grouped.evening).toHaveLength(1)
  })
})
