import test from 'node:test'
import assert from 'node:assert/strict'

import {
  DEFAULT_PAGE_SIZE,
  PAGE_SIZE_OPTIONS,
  clampPage,
  pageCount,
  paginate,
} from './pagination.js'

const numbers = Array.from({ length: 23 }, (_, index) => index + 1)

test('page size options contain the default and stay positive', () => {
  assert.ok(PAGE_SIZE_OPTIONS.includes(DEFAULT_PAGE_SIZE))
  assert.ok(PAGE_SIZE_OPTIONS.every((size) => size > 0))
})

test('pageCount rounds up and never drops below one', () => {
  assert.equal(pageCount(0, 10), 1)
  assert.equal(pageCount(10, 10), 1)
  assert.equal(pageCount(11, 10), 2)
  assert.equal(pageCount(23, 10), 3)
  assert.equal(pageCount(10, 0), 1)
})

test('paginate slices the requested page', () => {
  const first = paginate(numbers, { page: 1, pageSize: 10 })
  assert.deepEqual(first.items, [1, 2, 3, 4, 5, 6, 7, 8, 9, 10])
  assert.equal(first.page, 1)
  assert.equal(first.pages, 3)

  const last = paginate(numbers, { page: 3, pageSize: 10 })
  assert.deepEqual(last.items, [21, 22, 23])
  assert.equal(last.page, 3)
  assert.equal(last.pages, 3)
})

test('paginate clamps pages outside the available range', () => {
  assert.equal(paginate(numbers, { page: 9, pageSize: 10 }).page, 3)
  assert.equal(paginate(numbers, { page: 0, pageSize: 10 }).page, 1)
  assert.equal(paginate(numbers, { page: -2, pageSize: 10 }).page, 1)
})

test('paginate handles an empty list without producing a phantom page', () => {
  const empty = paginate([], { page: 4, pageSize: 10 })
  assert.deepEqual(empty.items, [])
  assert.equal(empty.page, 1)
  assert.equal(empty.pages, 1)
})

test('clampPage falls back to the first page for unusable input', () => {
  assert.equal(clampPage(undefined, 23, 10), 1)
  assert.equal(clampPage('2', 23, 10), 2)
})
