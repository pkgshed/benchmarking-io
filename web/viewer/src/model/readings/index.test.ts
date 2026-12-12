import { describe, expect, it } from 'vitest';
import type { RunIndex } from '../access';
import { findingsOf, type Reading, runWarningsOf } from './index';

const reading = (fields: Partial<Reading>): Reading => ({
  kind: 'tail',
  severity: 'notable',
  testId: 'random/randread-4k',
  run: 0 as RunIndex,
  scope: '',
  fact: '',
  meaning: '',
  weight: 0.5,
  ...fields,
});

const everyRun = () => true;

describe('findingsOf', () => {
  it('orders warnings first, then the strongest effects', () => {
    // Arrange
    const readings = [
      reading({ fact: 'weak', weight: 0.2 }),
      reading({ fact: 'strong', weight: 0.9, kind: 'spikes' }),
      reading({ fact: 'warning', severity: 'warning', kind: 'durability' }),
    ];

    // Act
    const findings = findingsOf(readings, everyRun);

    // Assert
    expect(findings.map((finding) => finding.fact)).toEqual(['warning', 'strong', 'weak']);
  });

  it('leaves out information, warnings about whole runs, and hidden runs', () => {
    // Arrange
    const readings = [
      reading({ fact: 'info', severity: 'info' }),
      reading({ fact: 'run warning', severity: 'warning', testId: null }),
      reading({ fact: 'hidden', run: 1 as RunIndex }),
      reading({ fact: 'kept' }),
    ];

    // Act
    const findings = findingsOf(readings, (run) => run === 0);

    // Assert
    expect(findings.map((finding) => finding.fact)).toEqual(['kept']);
  });

  it('keeps at most two findings of one kind', () => {
    // Arrange
    const readings = [0.9, 0.8, 0.7].map((weight) =>
      reading({ fact: `tail ${weight}`, weight, testId: `random/test-${weight}` }),
    );

    // Act
    const findings = findingsOf([...readings, reading({ fact: 'spikes', kind: 'spikes', weight: 0.1 })], everyRun);

    // Assert
    expect(findings.map((finding) => finding.fact)).toEqual(['tail 0.9', 'tail 0.8', 'spikes']);
  });
});

describe('findingsOf in a comparison', () => {
  it('keeps one finding of a kind per test, from the run in which it is strongest', () => {
    // Arrange
    const readings = [
      reading({ fact: 'run 0', weight: 0.6 }),
      reading({ fact: 'run 1', weight: 0.8, run: 1 as RunIndex }),
      reading({ fact: 'other test', weight: 0.5, testId: 'random/randwrite-4k' }),
    ];

    // Act
    const findings = findingsOf(readings, everyRun);

    // Assert
    expect(findings.map((finding) => finding.fact)).toEqual(['run 1', 'other test']);
  });
});

describe('runWarningsOf', () => {
  it('picks the warnings about one whole run', () => {
    // Arrange
    const readings = [
      reading({ fact: 'run 0', severity: 'warning', testId: null }),
      reading({ fact: 'run 1', severity: 'warning', testId: null, run: 1 as RunIndex }),
      reading({ fact: 'test warning', severity: 'warning' }),
    ];

    // Act
    const warnings = runWarningsOf(readings, 0 as RunIndex);

    // Assert
    expect(warnings.map((warning) => warning.fact)).toEqual(['run 0']);
  });
});
