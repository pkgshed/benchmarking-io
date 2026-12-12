// Number formatting. Throughput uses decimal units, as drive
// specifications do; sizes use binary units.
import type { Float } from './model/generated';

/** Shown where a value is missing. */
export const missing = '–';

export const isNumber = (value: Float | undefined): value is number =>
  typeof value === 'number' && Number.isFinite(value);

/** Rounds to the given decimals and drops trailing zeros. */
export const trim = (value: number, decimals: number): string => String(Number(value.toFixed(decimals)));

/** Keeps about three significant digits for values below 1000. */
export const threeDigits = (value: number): string => {
  const magnitude = Math.abs(value);
  return trim(value, magnitude >= 100 ? 0 : magnitude >= 10 ? 1 : 2);
};

export function bandwidth(bytesPerSecond: Float | undefined): string {
  if (!isNumber(bytesPerSecond)) {
    return missing;
  }
  if (bytesPerSecond === 0) {
    return '0';
  }
  const megabytes = bytesPerSecond / 1e6;
  if (megabytes >= 1000) {
    return `${trim(megabytes / 1000, 2)} GB/s`;
  }
  if (megabytes >= 1) {
    return `${threeDigits(megabytes)} MB/s`;
  }
  return `${threeDigits(bytesPerSecond / 1e3)} kB/s`;
}

/** Formats a count with a k or M suffix, as on an IOPS axis. */
export function count(value: Float | undefined): string {
  if (!isNumber(value)) {
    return missing;
  }
  if (value >= 1e6) {
    return `${trim(value / 1e6, 2)}M`;
  }
  if (value >= 1e3) {
    return `${trim(value / 1e3, 1)}k`;
  }
  return threeDigits(value);
}

export const iops = (value: Float | undefined): string => (isNumber(value) ? `${count(value)} IOPS` : missing);

export function latency(nanoseconds: Float | undefined): string {
  if (!isNumber(nanoseconds)) {
    return missing;
  }
  if (nanoseconds === 0) {
    return '0';
  }
  if (nanoseconds >= 1e9) {
    return `${threeDigits(nanoseconds / 1e9)} s`;
  }
  if (nanoseconds >= 1e6) {
    return `${threeDigits(nanoseconds / 1e6)} ms`;
  }
  if (nanoseconds >= 1e3) {
    return `${threeDigits(nanoseconds / 1e3)} µs`;
  }
  return `${Math.round(nanoseconds)} ns`;
}

const binaryUnits = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB'] as const;

export function bytes(value: Float | undefined): string {
  if (!isNumber(value)) {
    return missing;
  }
  let scaled = value;
  let unit = 0;
  while (scaled >= 1024 && unit < binaryUnits.length - 1) {
    scaled /= 1024;
    unit += 1;
  }
  return `${trim(scaled, 2)} ${binaryUnits[unit]}`;
}

/** Formats a size in decimal units, as drive capacities are given. */
export function decimalBytes(value: Float | undefined): string {
  if (!isNumber(value)) {
    return missing;
  }
  if (value >= 1e12) {
    return `${threeDigits(value / 1e12)} TB`;
  }
  if (value >= 1e9) {
    return `${threeDigits(value / 1e9)} GB`;
  }
  return `${threeDigits(value / 1e6)} MB`;
}

/** Formats a duration as 1h05m, 5m03s or 45s. */
export function duration(seconds: Float | undefined): string {
  if (!isNumber(seconds)) {
    return missing;
  }
  const whole = Math.round(seconds);
  const hours = Math.floor(whole / 3600);
  const minutes = Math.floor((whole % 3600) / 60);
  const rest = whole % 60;
  if (hours > 0) {
    return `${hours}h${String(minutes).padStart(2, '0')}m`;
  }
  if (minutes > 0) {
    return `${minutes}m${String(rest).padStart(2, '0')}s`;
  }
  return `${rest}s`;
}

/** Minutes and seconds, for timelines of two minutes or more. */
export function clock(seconds: Float | undefined): string {
  if (!isNumber(seconds)) {
    return missing;
  }
  const whole = Math.round(seconds);
  return `${Math.floor(whole / 60)}:${String(whole % 60).padStart(2, '0')}`;
}

export const seconds = (value: Float | undefined): string => (isNumber(value) ? `${trim(value, 1)} s` : missing);

/** Formats a ratio, where 1 is 100 %. */
export const percent = (ratio: Float | undefined): string =>
  isNumber(ratio) ? `${trim(ratio * 100, ratio >= 10 ? 0 : 1)}%` : missing;

export const percentile = (value: number): string => `p${trim(value, 4)}`;

const blockSizeUnits: Readonly<Record<string, string>> = { '': 'B', k: 'KiB', m: 'MiB', g: 'GiB' };

/** Turns fio's block sizes such as "4k" into "4 KiB". */
export function blockSize(text: string | undefined): string {
  const match = /^(\d+)([kmg]?)$/i.exec(text ?? '');
  if (!match?.[1]) {
    return text || missing;
  }
  return `${match[1]} ${blockSizeUnits[(match[2] ?? '').toLowerCase()]}`;
}

/** Capitalizes the first letter, for captions built from data. */
export const sentence = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1);
