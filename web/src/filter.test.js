import test from 'node:test'
import assert from 'node:assert/strict'

import { filterSkills, initialView, sourceCounts } from './filter.js'

const skills = [
  { name: 'alpha', description: 'Alpha skill', whenToUse: '', sourceId: 'agents', status: 'enabled' },
  { name: 'beta', description: 'Beta skill', whenToUse: '调试接口时使用', sourceId: 'agents', status: 'disabled' },
  { name: 'gamma', description: 'Gamma skill', whenToUse: '', sourceId: 'builtin', status: 'builtin' },
]

test('filters by name, description and whenToUse', () => {
  assert.deepEqual(filterSkills(skills, { query: 'alpha' }).map((s) => s.name), ['alpha'])
  assert.deepEqual(filterSkills(skills, { query: 'beta' }).map((s) => s.name), ['beta'])
  assert.deepEqual(filterSkills(skills, { query: '调试' }).map((s) => s.name), ['beta'])
  assert.equal(filterSkills(skills, { query: '  ' }).length, 3)
})

test('filters by source and status together', () => {
  assert.deepEqual(
    filterSkills(skills, { source: 'agents' }).map((s) => s.name),
    ['alpha', 'beta'],
  )
  assert.deepEqual(
    filterSkills(skills, { source: 'agents', status: 'disabled' }).map((s) => s.name),
    ['beta'],
  )
  assert.deepEqual(
    filterSkills(skills, { status: 'builtin' }).map((s) => s.name),
    ['gamma'],
  )
})

test('sourceCounts counts entries per source', () => {
  assert.deepEqual(sourceCounts(skills), { agents: 2, builtin: 1 })
})

test('initialView prefers the stored preference', () => {
  const storage = { getItem: () => 'table' }
  assert.equal(initialView(storage, 375), 'table')
  const brokenStorage = {
    getItem() {
      throw new Error('denied')
    },
  }
  assert.equal(initialView(brokenStorage, 1440), 'table')
})

test('initialView defaults by viewport width', () => {
  assert.equal(initialView(null, 375), 'cards')
  assert.equal(initialView(null, 1023), 'cards')
  assert.equal(initialView(null, 1024), 'table')
})
