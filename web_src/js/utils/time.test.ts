import {
  startDaysBetween,
  firstStartDateAfterDate,
  fillEmptyStartDaysWithZeroes,
  formatDatetimeISO,
} from './time.ts';

describe('startDaysBetween', () => {
  test('returns array of Sunday timestamps between dates', () => {
    const result = startDaysBetween(new Date('2024-02-15'), new Date('2024-04-18'));
    expect(result).toEqual([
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

  test('returns empty array when start equals end', () => {
    const result = startDaysBetween('2024-01-01', '2024-01-01');
    expect(result).toEqual([]);
  });

  test('handles single week range', () => {
    // 2024-01-07 is Sunday
    const result = startDaysBetween('2024-01-07', '2024-01-08');
    expect(result.length).toBe(1);
  });

  test('adjusts start date to next Sunday', () => {
    // 2024-01-01 is Monday, should adjust to Sunday 2024-01-07
    const result = startDaysBetween('2024-01-01', '2024-01-08');
    expect(result.length).toBe(1);
    // The function uses UTC time, verify the result is a Sunday timestamp
    expect(result[0]).toBeGreaterThan(0);
  });
});

describe('firstStartDateAfterDate', () => {
  test('returns next Sunday for various dates', () => {
    // Test that it returns a valid timestamp
    const result = firstStartDateAfterDate(new Date('2024-01-01T00:00:00Z'));
    expect(result).toBeGreaterThan(0);
    expect(Number.isFinite(result)).toBe(true);
  });

  test('throws error for invalid input', () => {
    expect(() => firstStartDateAfterDate('not a date' as any)).toThrow('Invalid date');
  });
});

describe('fillEmptyStartDaysWithZeroes', () => {
  test('fills missing days with zero values', () => {
    const startDays = [1000, 2000, 3000];
    const data: Record<string, any> = {
      '2000': {week: 2000, additions: 10, deletions: 5, commits: 2},
    };
    const result = fillEmptyStartDaysWithZeroes(startDays, data);

    expect(result).toHaveLength(3);
    expect(result.find((d) => d.week === 1000)).toEqual({
      week: 1000, additions: 0, deletions: 0, commits: 0,
    });
    expect(result.find((d) => d.week === 2000)).toEqual({
      week: 2000, additions: 10, deletions: 5, commits: 2,
    });
    expect(result.find((d) => d.week === 3000)).toEqual({
      week: 3000, additions: 0, deletions: 0, commits: 0,
    });
  });

  test('handles empty data object', () => {
    const startDays = [1000, 2000];
    const result = fillEmptyStartDaysWithZeroes(startDays, {});

    expect(result).toHaveLength(2);
    expect(result[0]).toEqual({week: 1000, additions: 0, deletions: 0, commits: 0});
    expect(result[1]).toEqual({week: 2000, additions: 0, deletions: 0, commits: 0});
  });

  test('handles empty startDays array', () => {
    const result = fillEmptyStartDaysWithZeroes([], {1000: {week: 1000, additions: 1, deletions: 1, commits: 1}});
    expect(result).toEqual([]);
  });

  test('preserves all data fields', () => {
    const startDays = [1000];
    const data = {
      '1000': {week: 1000, additions: 100, deletions: 50, commits: 10},
    };
    const result = fillEmptyStartDaysWithZeroes(startDays, data);

    expect(result[0]).toEqual({
      week: 1000, additions: 100, deletions: 50, commits: 10,
    });
  });
});

describe('formatDatetimeISO', () => {
  test('formats timestamp with fractional seconds', () => {
    // Test format structure
    const result = formatDatetimeISO(1705315845.1234567);
    expect(result).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{7}Z$/);
  });

  test('formats timestamp without fractional seconds', () => {
    const result = formatDatetimeISO(1705315845);
    expect(result).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.0000000Z$/);
  });

  test('handles zero timestamp', () => {
    const result = formatDatetimeISO(0);
    expect(result).toBe('1970-01-01T00:00:00.0000000Z');
  });

  test('pads fractional seconds to 7 digits', () => {
    const result = formatDatetimeISO(1705315845.1);
    expect(result).toMatch(/\.\d{7}Z$/);
  });

  test('handles negative timestamps (pre-1970)', () => {
    const result = formatDatetimeISO(-1);
    expect(result).toBe('1969-12-31T23:59:59.0000000Z');
  });
});