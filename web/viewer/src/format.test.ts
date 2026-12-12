import { describe, expect, it } from 'vitest';
import * as format from './format';

describe('format', () => {
  it.each([
    [512.4e6, '512 MB/s'],
    [3_512e6, '3.51 GB/s'],
    [850e3, '850 kB/s'],
    [0, '0'],
    [null, '–'],
  ])('formats %s bytes per second as %s', (value, want) => {
    // Act
    const got = format.bandwidth(value);

    // Assert
    expect(got).toBe(want);
  });

  it.each([
    [812, '812 IOPS'],
    [245_320, '245.3k IOPS'],
    [1_250_000, '1.25M IOPS'],
    [Number.NaN, '–'],
  ])('formats %s operations per second as %s', (value, want) => {
    // Act
    const got = format.iops(value);

    // Assert
    expect(got).toBe(want);
  });

  it.each([
    [850, '850 ns'],
    [85_230, '85.2 µs'],
    [1_234_000, '1.23 ms'],
    [2.5e9, '2.5 s'],
    [0, '0'],
  ])('formats a latency of %s ns as %s', (value, want) => {
    // Act
    const got = format.latency(value);

    // Assert
    expect(got).toBe(want);
  });

  it.each([
    [45, '45s'],
    [303, '5m03s'],
    [3900, '1h05m'],
  ])('formats %s seconds as %s', (value, want) => {
    // Act
    const got = format.duration(value);

    // Assert
    expect(got).toBe(want);
  });

  it.each([
    ['4k', '4 KiB'],
    ['1m', '1 MiB'],
    ['512', '512 B'],
    ['odd', 'odd'],
  ])('formats the block size %s as %s', (value, want) => {
    // Act
    const got = format.blockSize(value);

    // Assert
    expect(got).toBe(want);
  });

  it('formats ratios as percentages and percentiles with a p', () => {
    // Act
    const ratio = format.percent(1.276);
    const tail = format.percentile(99.99);

    // Assert
    expect(ratio).toBe('127.6%');
    expect(tail).toBe('p99.99');
  });
});
