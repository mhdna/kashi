import { readFileSync } from 'node:fs'
import path from 'node:path'
import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { buildTimesheet } from '@/utils/attendanceSessions'
import AttendanceReport from './AttendanceReport.vue'
import { setReportLang } from './reportI18n'
import { barOption, donutOption, heatmapOption } from './reportKit'
import { buildPeople } from './reportRows'
import RptKpis from './RptKpis.vue'
import RptTable from './RptTable.vue'

// The composable pulls in the app's router, which only the running app has.
vi.mock('@/composables/useAttendanceAutoOut', () => ({ isHighlighted: () => false }))

const staff = [
  { id: 1, name: 'Omar H.', branch_id: 1, attendance_user_id: '10' },
  { id: 2, name: 'Lama Haddad', branch_id: 2, attendance_user_id: '11' },
]
const punch = (who, date, time, type) => ({ branch_id: who.branch_id, attendance_user_id: who.attendance_user_id, salesperson_name: who.name, event_date: date, event_time: time, type })
const [omar, lama] = staff

function ctxOf (attendance, over = {}) {
  return {
    from: '2026-11-01',
    to: '2026-11-07',
    attendance,
    autoIn: null,
    autoOut: null,
    attendanceError: '',
    branchIds: [],
    branchNames: { 1: 'Centro', 2: 'Hara' },
    multiBranch: true,
    people: buildPeople({ staff, timesheet: buildTimesheet(attendance) }),
    employees: [],
    hiddenPeople: [],
    togglePerson: null,
    ...over,
  }
}

let wrapper = null
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  setReportLang('en')
})
function show (attendance, parts, over) {
  wrapper = mount(AttendanceReport, { props: { ctx: ctxOf(attendance, over), parts } })
  return wrapper
}
const texts = list => list.map(x => x.text())
const cells = tr => texts(tr.findAll('td'))
const minutes = text => {
  const m = /^(\d+)h (\d\d)m$/.exec(text)
  return m ? Number(m[1]) * 60 + Number(m[2]) : 0
}

describe('attendance by employee', () => {
  const week = [
    punch(omar, '2026-11-02', '09:00:00', 'IN'), punch(omar, '2026-11-02', '13:00:00', 'OUT'),
    punch(omar, '2026-11-02', '14:00:00', 'IN'), punch(omar, '2026-11-02', '18:00:00', 'OUT'),
    punch(omar, '2026-11-03', '09:30:00', 'IN'),
  ]

  it('is one table: name, header, a row a day, the total, then the figures', () => {
    const w = show(week, ['detail'])
    expect(w.findAll('table')).toHaveLength(1)
    const [name, header] = w.findAll('thead tr')
    expect(texts(name.findAll('th'))).toEqual(['Omar H. | Centro'])
    expect(texts(header.findAll('th'))).toEqual(['Date', 'In and out', 'Breaks', 'Worked', 'Note'])

    const days = w.findAll('.rpt-days__day')
    expect(days).toHaveLength(7)
    // A day without punches is empty cells, not dashes.
    expect(cells(days[0]).slice(1)).toEqual(['', '', '', 'No punches'])
    expect(cells(days[1]).slice(1).map(c => c.replaceAll(/[⁦⁩]/g, ''))).toEqual(['09:00-13:00, 14:00-18:00', '1h 00m', '8h 00m', ''])
    expect(cells(days[2]).slice(1).map(c => c.replaceAll(/[⁦⁩]/g, ''))).toEqual(['09:30-?', '', '', 'Missing punch'])
    expect(days[2].findAll('td.rpt-row--warn')).toHaveLength(5)
    expect(days[1].findAll('td.rpt-row--warn')).toHaveLength(0)

    expect(cells(w.find('.rpt-days__total'))).toEqual(['Total', '', '1h 00m', '8h 00m', ''])
    expect(w.findAll('.rpt-days__figures').map(tr => cells(tr).slice(0, 2))).toEqual([
      ['Days worked', '2'], ['Average day', '4h 00m'], ['Days missing a punch', '1'], ['Avg in', '09:15'], ['Avg out', '18:00'],
    ])
  })

  it('puts a month side by side in two halves, every day once and in order', () => {
    for (const [to, count] of [['2026-11-11', 11], ['2026-11-30', 30]]) {
      const w = show(week, ['detail'], { to })
      const rows = w.findAll('.rpt-days__day').map(tr => cells(tr))
      expect(rows).toHaveLength(Math.ceil(count / 2))
      const dates = [...rows.map(r => r[0]), ...rows.map(r => r[4])].filter(Boolean)
      expect(dates.map(d => Number(/\d+/.exec(d)[0]))).toEqual(Array.from({ length: count }, (_, i) => i + 1))
      expect(cells(w.find('.rpt-days__total'))).toEqual(['Total', '', '', '', '', '', '1h 00m', '8h 00m'])
      expect(w.findAll('.rpt-days__figures').map(tr => cells(tr))).toEqual([
        ['Days worked', '2', 'Avg in', '09:15'], ['Average day', '4h 00m', 'Avg out', '18:00'], ['Days missing a punch', '1', '', ''],
      ])
      // The yellow cells are explained, and every row spans the whole width.
      expect(w.text()).toContain('missing an IN or OUT punch')
      for (const tr of w.findAll('tr')) {
        const span = [...tr.element.children].reduce((sum, c) => sum + Number(c.getAttribute('colspan') ?? 1), 0)
        expect(span).toBe(8)
      }
      // No empty column between the halves, only a heavier line.
      const [, header] = w.findAll('thead tr')
      expect(texts(header.findAll('th'))).toEqual(['Date', 'In and out', 'Breaks', 'Worked', 'Date', 'In and out', 'Breaks', 'Worked'])
      expect(w.findAll('.rpt-days__split')).toHaveLength(w.findAll('tr').length - 1)
      w.unmount()
      wrapper = null
    }
  })

  it('explains yellow only when there is some', () => {
    const w = show(week.slice(0, 4), ['detail', 'grid'], { to: '2026-11-30' })
    expect(w.text()).not.toContain('missing an IN or OUT punch')
    expect(w.find('.rpt-key').exists()).toBe(false)
  })

  it('hides a person from their name row', async () => {
    const togglePerson = vi.fn()
    const w = show(week, ['detail'], { togglePerson })
    await w.find('.rpt-days__name button').trigger('click')
    expect(togglePerson).toHaveBeenCalledWith('sp:1', 'Omar H.')
  })

  it('draws nothing for no punches, and in Arabic uses Arabic headings', () => {
    expect(show([], ['detail']).findAll('table')).toHaveLength(0)
    wrapper.unmount()
    setReportLang('ar')
    const w = show(week, ['detail'])
    expect(texts(w.findAll('thead tr')[1].findAll('th'))).toEqual(['التاريخ', 'دخول - خروج', 'الاستراحات', 'ساعات العمل', 'ملاحظة'])
  })

  it('adds up: the days shown make the total, which is the hours table\'s', () => {
    let seed = 11
    const rnd = n => (seed = (seed * 16_807) % 2_147_483_647) % n
    const clock = m => `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}:00`
    for (let run = 0; run < 200; run++) {
      const last = 1 + rnd(30)
      const to = `2026-11-${String(last).padStart(2, '0')}`
      const events = []
      for (const who of staff) {
        for (let d = 1; d <= last; d++) {
          if (rnd(4) === 0) {continue}
          const date = `2026-11-${String(d).padStart(2, '0')}`
          let at = 480 + rnd(90)
          for (let s = 0; s <= rnd(3); s++) {
            events.push(punch(who, date, clock(at), 'IN'))
            at += 60 + rnd(150)
            if (rnd(10) > 0) {events.push(punch(who, date, clock(at), 'OUT'))}
            at += 10 + rnd(60)
          }
        }
      }
      const w = show(events, ['hours', 'detail'], { to })
      const people = w.findAll('.rpt-days')
      const summary = w.findAll('.rpt-section tbody tr').map(tr => cells(tr))
      let all = 0
      for (const table of people) {
        const total = cells(table.find('.rpt-days__total')).filter(Boolean)
        const split = last > 10
        const at = split ? [3, 7] : [3]
        const worked = table.findAll('.rpt-days__day').flatMap(tr => at.map(i => minutes(cells(tr)[i]))).reduce((a, b) => a + b, 0)
        expect(minutes(total.at(-1))).toBe(worked)
        const name = table.find('.rpt-days__name').text().split(' | ')[0]
        expect(summary.find(r => r[1] === name)[4]).toBe(total.at(-1))
        all += worked
      }
      if (people.length > 0) {
        expect(minutes(cells(w.find('.rpt-section tfoot tr'))[4])).toBe(all)
      }
      w.unmount()
      wrapper = null
    }
  })
})

describe('branch legend', () => {
  it('keeps each branch name with its own square in Arabic', () => {
    // Inline items let two Latin names swap places against their squares.
    const css = readFileSync(path.resolve('src/styles/report-sheet.css'), 'utf8')
    expect(/\.rpt-legend-item \{([^}]*)\}/.exec(css)[1]).toContain('display: inline-block')
  })
})

describe('month calendar', () => {
  it('shows plain hours, blank days off, and yellow only for a missing punch', () => {
    const w = show([
      punch(lama, '2026-11-02', '09:00:00', 'IN'), punch(lama, '2026-11-02', '17:30:00', 'OUT'),
      punch(lama, '2026-11-03', '09:00:00', 'IN'),
    ], ['grid'])
    expect(cells(w.find('.rpt-calendar tbody tr'))).toEqual(['Lama Haddad', '', '8.5', '!', '', '', '', '', '8.5'])
    expect(texts(w.findAll('.rpt-cell--warn'))).toEqual(['!'])
    expect(w.findAll('.rpt-calendar [style]')).toHaveLength(0)
  })
})

describe('the spreadsheet look', () => {
  it('lists headline figures as table rows, with a hint column only if used', () => {
    const w = mount(RptKpis, { props: { items: [{ label: 'Sales', value: '12' }, { label: 'Net', value: '$5', hint: 'after returns' }] } })
    expect(w.findAll('tr').map(tr => cells(tr))).toEqual([['Sales', '12', ''], ['Net', '$5', 'after returns']])
    const plain = mount(RptKpis, { props: { items: [{ label: 'Sales', value: '12' }] } })
    expect(cells(plain.find('tr'))).toEqual(['Sales', '12'])
  })

  it('keeps codes and dates on one line and lines figures up at the end', () => {
    const w = mount(RptTable, { props: {
      columns: [{ key: 'name', title: 'Product' }, { key: 'product_code', title: 'Code' }, { key: 'at', title: 'Day', type: 'date' }, { key: 'net', title: 'Net', type: 'money' }],
      rows: [{ name: 'Shirt', product_code: 'TT100-2', at: '2026-11-02', net: 1250 }],
      total: { name: 'Total', net: 1250 },
    } })
    expect(w.findAll('tbody td').map(td => td.classes())).toEqual([[], ['rpt-nowrap'], ['rpt-nowrap'], ['rpt-right']])
    expect(cells(w.find('tfoot tr'))).toEqual(['Total', '', '', '$12.50'])
  })

  it('has no rounded corners, shadows or zebra rows', () => {
    const css = readFileSync(path.resolve('src/styles/report-sheet.css'), 'utf8').replaceAll(/\/\*[\s\S]*?\*\//g, '')
    expect(css).not.toMatch(/border-radius|box-shadow|nth-child|gradient/)
    const charts = [
      barOption({ categories: ['a'], series: [{ name: 's', data: [1] }] }),
      barOption({ categories: ['a'], series: [{ name: 's', data: [1] }], horizontal: true }),
      donutOption({ items: [{ name: 'a', value: 1 }] }),
      heatmapOption({ cells: [{ weekday: 1, hour: 9, value: 1 }] }),
    ]
    expect(JSON.stringify(charts)).not.toMatch(/borderRadius|roundRect/)
  })

  it('writes no long dashes or dot separators in the report texts', () => {
    const dir = path.resolve('src/components/reports')
    for (const file of ['Attendance', 'Branches', 'BusyTimes', 'Customers', 'Feedback', 'Payments', 'ProductGroup', 'Products', 'Salesperson', 'Summary'].map(n => `${n}Report.vue`).concat('reportKit.js', 'reportArabic.js')) {
      expect(readFileSync(path.join(dir, file), 'utf8'), file).not.toMatch(/[—–·•]/)
    }
  })
})
