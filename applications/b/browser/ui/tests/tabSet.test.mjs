import assert from 'node:assert/strict';
import test from 'node:test';
import { TabSet } from '../scripts/view/tabSet.js';

const tab = (id, extra = {}) => ({ id, title: id, url: `https://${id}.test/`, ...extra });

test('tabs keep the order they opened in while Chromium reorders them by use', () => {
  const tabs = new TabSet();
  assert.equal(tabs.update([tab('b'), tab('a')]), true);
  assert.deepEqual(tabs.pages.map(page => page.id), ['a', 'b'], 'Chromium lists the newest first');
  assert.equal(tabs.active, 'b', 'the first listed tab is viewed when none was');

  tabs.update([tab('a'), tab('c'), tab('b')]);
  assert.deepEqual(tabs.pages.map(page => page.id), ['a', 'b', 'c']);
  assert.equal(tabs.active, 'b', 'the viewed tab stays viewed');

  tabs.update([tab('c'), tab('a')]);
  assert.deepEqual(tabs.pages.map(page => page.id), ['a', 'c']);
  assert.equal(tabs.active, 'c', 'a closed tab hands over to the first listed one');
});

test('an explicit selection wins, and an unchanged list reports no change', () => {
  const tabs = new TabSet();
  tabs.update([tab('a'), tab('b')]);
  assert.equal(tabs.update([tab('a'), tab('b')], 'b'), true);
  assert.equal(tabs.active, 'b');
  assert.equal(tabs.selected.id, 'b');
  assert.equal(tabs.update([tab('a'), tab('b')]), false);
  assert.equal(tabs.update([tab('a'), tab('b')], 'missing'), false, 'a missing tab cannot be selected');
});

test('a new tab opened from the viewed tab is followed only soon after a click', () => {
  const tabs = new TabSet();
  tabs.update([tab('a')], 'a', 0);
  tabs.expectPopup(1000);
  tabs.update([tab('a'), tab('other', { openerId: 'x' })], undefined, 1500);
  assert.equal(tabs.active, 'a', 'a tab opened by another page is not followed');
  tabs.update([tab('a'), tab('other', { openerId: 'x' }), tab('popup', { openerId: 'a' })], undefined, 2000);
  assert.equal(tabs.active, 'popup');

  const late = new TabSet();
  late.update([tab('a')], 'a', 0);
  late.expectPopup(0);
  late.update([tab('a'), tab('popup', { openerId: 'a' })], undefined, 5000);
  assert.equal(late.active, 'a', 'too late to be this click\'s popup');
});

test('only the latest tab request applies, and navigations update the list', () => {
  const tabs = new TabSet();
  const first = tabs.beginRefresh();
  const second = tabs.beginRefresh();
  assert.equal(tabs.isLatest(first), false);
  assert.equal(tabs.isLatest(second), true);
  tabs.update([tab('a')]);
  assert.equal(tabs.isLatest(second), false, 'applying a list makes earlier requests stale');

  tabs.navigated('a', 'https://moved.test/');
  assert.equal(tabs.selected.url, 'https://moved.test/');
});
