import { describe, expect, it } from 'vitest'
import { attachmentText, attachmentTitle } from './emailAttachments'
import fixture from './testdata/email_report_preview_split.json'

describe('email attachments', () => {
  it('the reported case: a split report says how many files, one per register', () => {
    expect(attachmentText(fixture)).toBe('3 files, one per register')
    expect(attachmentTitle(fixture).split('\n')).toEqual(fixture.filenames)
  })

  it('one file shows its name', () => {
    expect(attachmentText({ filename: 'gb.xlsx', filenames: ['gb.xlsx'] })).toBe('gb.xlsx')
    // A split report of a single register is still one file, named after it.
    expect(attachmentText({ filename: 'gb.xlsx', filenames: ['gb-centro-ct1.xlsx'] })).toBe('gb-centro-ct1.xlsx')
  })

  it('an older server without filenames falls back to filename', () => {
    expect(attachmentText({ filename: 'gb.csv' })).toBe('gb.csv')
    expect(attachmentTitle({ filename: 'gb.csv' })).toBe('gb.csv')
    expect(attachmentText(null)).toBe('')
    expect(attachmentText({ filenames: [] })).toBe('')
  })
})
