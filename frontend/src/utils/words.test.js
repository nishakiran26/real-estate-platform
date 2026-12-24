import { describe, expect, it } from 'vitest'
import { wordCount } from './words'

describe('wordCount', () => {
  it('counts words as the server does', () => {
    expect(wordCount('')).toBe(0)
    expect(wordCount('   ')).toBe(0)
    expect(wordCount(null)).toBe(0)
    expect(wordCount('Nice flat.')).toBe(2)
    expect(wordCount('  2 BHK,\n\tnear   the station ')).toBe(5)
  })
})
