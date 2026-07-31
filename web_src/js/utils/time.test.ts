import {startDaysBetween, firstStartDateAfterDate, fillEmptyStartDaysWithZeroes, formatDatetimeISO} from './time.ts';
import type {DayDataObject} from './time.ts';

test('startDaysBetween', () => {
  expect(startDaysBetween(new Date('2024-02-15'), new Date('2024-04-18'))).toEqual([
    1708214400000,
    1708819200000,
    1709424000000,
    1710028800000,
    1710633600000,
    1711238400000,
    1711843200000,
    1712448000000,
    1713052800000,
  ]);
});

test('firstStartDateAfterDate - Sunday returns next Sunday', () => {
  // 2024-03-17 is a Sunday
  const date = new Date(Date.UTC(2024, 2, 17));
  const result = firstStartDateAfterDate(date);
  // Next Sunday: 2024-03-24
  expect(result).toBe(new Date(Date.UTC(2024, 2, 24)).valueOf());
});

test('firstStartDateAfterDate - Monday returns upcoming Sunday', () => {
  // 2024-03-18 is a Monday
  const date = new Date(Date.UTC(2024, 2, 18));
  const result = firstStartDateAfterDate(date);
  // Next Sunday: 2024-03-24
  expect(result).toBe(new Date(Date.UTC(2024, 2, 24)).valueOf());
});

test('firstStartDateAfterDate - Saturday returns next day Sunday', () => {
  // 2024-03-16 is a Saturday
  const date = new Date(Date.UTC(2024, 2, 16));
  const result = firstStartDateAfterDate(date);
  // Next Sunday: 2024-03-17
  expect(result).toBe(new Date(Date.UTC(2024, 2, 17)).valueOf());
});

test('firstStartDateAfterDate - throws for invalid input', () => {
  expect(() => firstStartDateAfterDate('not a date' as any)).toThrow('Invalid date');
});

test('fillEmptyStartDaysWithZeroes - fills missing days', () => {
  const ts1 = 1708214400000;
  const ts2 = 1708819200000;
  const ts3 = 1709424000000;
  const startDays = [ts1, ts2, ts3];
  const data: DayDataObject = {
    [ts1]: {week: ts1, additions: 5, deletions: 2, commits: 1},
    // ts2 missing
    [ts3]: {week: ts3, additions: 10, deletions: 0, commits: 3},
  };
  const result = fillEmptyStartDaysWithZeroes(startDays, data);
  expect(result).toHaveLength(3);
  expect(result[0]).toEqual({week: ts1, additions: 5, deletions: 2, commits: 1});
  expect(result[1]).toEqual({week: ts2, additions: 0, deletions: 0, commits: 0});
  expect(result[2]).toEqual({week: ts3, additions: 10, deletions: 0, commits: 3});
});

test('fillEmptyStartDaysWithZeroes - all missing days', () => {
  const ts1 = 1708214400000;
  const startDays = [ts1];
  const result = fillEmptyStartDaysWithZeroes(startDays, {});
  expect(result).toEqual([{week: ts1, additions: 0, deletions: 0, commits: 0}]);
});

test('fillEmptyStartDaysWithZeroes - empty startDays', () => {
  const result = fillEmptyStartDaysWithZeroes([], {});
  expect(result).toEqual([]);
});

test('formatDatetimeISO - whole seconds', () => {
  // 2024-01-15T12:30:00Z = 1705321800
  expect(formatDatetimeISO(1705321800)).toBe('2024-01-15T12:30:00.0000000Z');
});

test('formatDatetimeISO - fractional seconds', () => {
  expect(formatDatetimeISO(1705321800.1234567)).toBe('2024-01-15T12:30:00.1234567Z');
});

test('formatDatetimeISO - zero fractional seconds', () => {
  expect(formatDatetimeISO(1705321800.0)).toBe('2024-01-15T12:30:00.0000000Z');
});

test('formatDatetimeISO - small fractional seconds are zero-padded', () => {
  expect(formatDatetimeISO(1705321800.5)).toBe('2024-01-15T12:30:00.5000000Z');
});
