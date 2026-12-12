import { describe, expect, it } from 'vitest';
import { loadRunReport } from '../test/fixture';
import type { RunIndex } from './access';
import {
  type Attribute,
  attributeId,
  attributesOf,
  differencesAmong,
  differsAmong,
  nameInText,
  namesBy,
} from './attributes';
import type { RunModel } from './generated';

// The fixture run has the labels cooling=heatsink and os=Debian 14 host.
const fixture = (): RunModel => loadRunReport().run;

const both: readonly RunIndex[] = [0 as RunIndex, 1 as RunIndex];

const find = (attributes: readonly Attribute[], title: string): Attribute => {
  const found = attributes.find((attribute) => attribute.title === title);
  if (!found) {
    throw new Error(`no attribute ${title}`);
  }
  return found;
};

describe('attributesOf', () => {
  it('lists the facts in a fixed order, then the labels', () => {
    // Act
    const attributes = attributesOf([fixture()]);

    // Assert
    expect(attributes.map((attribute) => attribute.title)).toEqual([
      'Status',
      'Started',
      'Duration',
      'Profile',
      'Working set',
      'Runtimes',
      'Ramp-up',
      'Settle time',
      'I/O engine',
      'Target',
      'Filesystem',
      'Block device',
      'Disks',
      'Host',
      'Operating system',
      'Kernel',
      'CPU',
      'Memory',
      'fio',
      'cooling',
    ]);
  });

  it('keeps what diskbench detected and puts the label of the same key next to it', () => {
    // Act
    const os = find(attributesOf([fixture()]), 'Operating system');

    // Assert
    expect(os.kind).toBe('detected');
    expect(os.values).toEqual(['Debian GNU/Linux forky/sid']);
    expect(os.stated).toEqual(['Debian 14 host']);
  });

  it('lists a label that matches no fact as a row of its own', () => {
    // Act
    const cooling = find(attributesOf([fixture()]), 'cooling');

    // Assert
    expect(cooling).toEqual({ key: 'cooling', title: 'cooling', kind: 'label', values: ['heatsink'], stated: [''] });
  });

  it('gives a run without a label an empty value', () => {
    // Arrange
    const unlabelled = { ...fixture(), labels: {} };
    const other = { ...fixture(), labels: { raid: 'raid10', cooling: 'none' } };

    // Act
    const attributes = attributesOf([fixture(), unlabelled, other]);

    // Assert
    expect(find(attributes, 'cooling').values).toEqual(['heatsink', '', 'none']);
    expect(find(attributes, 'raid').values).toEqual(['', '', 'raid10']);
    expect(find(attributes, 'Operating system').stated).toEqual(['Debian 14 host', '', '']);
  });

  it('never takes a label from what an object inherits', () => {
    // Arrange
    const inherited = Object.create({ os: 'inherited', raid: 'inherited' }) as Record<string, string>;
    const run = { ...fixture(), labels: inherited };

    // Act
    const attributes = attributesOf([run]);

    // Assert
    expect(attributes.some((attribute) => attribute.kind === 'label')).toBe(false);
    expect(attributes.every((attribute) => attribute.stated[0] === '')).toBe(true);
  });
});

describe('differsAmong', () => {
  it('finds no difference between a run and its copy', () => {
    // Arrange
    const attributes = attributesOf([fixture(), fixture()]);

    // Act
    const differences = differencesAmong(attributes, both);

    // Assert
    expect(differences).toEqual([]);
  });

  it('finds settings, detected facts and labels that differ', () => {
    // Arrange
    const base = fixture();
    const other: RunModel = {
      ...base,
      ioengine: 'io_uring',
      system: { ...base.system, kernel: '6.12.0' },
      labels: { ...base.labels, raid: 'raid10' },
    };

    // Act
    const differences = differencesAmong(attributesOf([base, other]), both);

    // Assert
    expect(differences.map(nameInText)).toEqual(['I/O engine', 'Kernel', 'label raid']);
  });

  it('counts a label on a detected fact as a difference of that fact', () => {
    // Arrange
    const base = fixture();
    const other = { ...base, labels: { ...base.labels, os: 'Debian 13 host' } };

    // Act
    const differences = differencesAmong(attributesOf([base, other]), both);

    // Assert
    expect(differences.map(nameInText)).toEqual(['Operating system']);
  });

  it('never counts how a run went', () => {
    // Arrange
    const base = fixture();
    const other = { ...base, status: 'interrupted' as const, startedAt: '2026-01-01 00:00 UTC', durationS: 1 };
    const attributes = attributesOf([base, other]);

    // Act
    const status = differsAmong(find(attributes, 'Status'), both);
    const differences = differencesAmong(attributes, both);

    // Assert
    expect(status).toBe(false);
    expect(differences).toEqual([]);
  });

  it('compares only the runs it is given', () => {
    // Arrange
    const base = fixture();
    const attributes = attributesOf([base, base, { ...base, ioengine: 'io_uring' }]);

    // Act
    const amongTheFirstTwo = differencesAmong(attributes, both);
    const amongAll = differencesAmong(attributes, [0 as RunIndex, 1 as RunIndex, 2 as RunIndex]);

    // Assert
    expect(amongTheFirstTwo).toEqual([]);
    expect(amongAll.map(nameInText)).toEqual(['I/O engine']);
  });
});

describe('namesBy', () => {
  const names = ['Run A', 'Run B', 'Run C'];

  it('calls each run by its value of the attribute', () => {
    // Arrange
    const base = fixture();
    const attributes = attributesOf([base, { ...base, ioengine: 'io_uring' }]);

    // Act
    const labels = namesBy(find(attributes, 'I/O engine'), ['Run A', 'Run B']);

    // Assert
    expect(labels).toEqual(['libaio', 'io_uring']);
  });

  it('adds the name where runs share a value, and keeps the name where a run has none', () => {
    // Arrange
    const base = fixture();
    const attributes = attributesOf([
      { ...base, labels: { raid: 'raid10' } },
      { ...base, labels: { raid: 'raid10' } },
      { ...base, labels: {} },
    ]);

    // Act
    const labels = namesBy(find(attributes, 'raid'), names);

    // Assert
    expect(labels).toEqual(['raid10 (Run A)', 'raid10 (Run B)', 'Run C']);
  });

  it('prefers what a label says over what diskbench detected', () => {
    // Arrange
    const base = fixture();
    const attributes = attributesOf([base, { ...base, labels: {} }]);

    // Act
    const labels = namesBy(find(attributes, 'Operating system'), ['Run A', 'Run B']);

    // Assert
    expect(labels).toEqual(['Debian 14 host', 'Debian GNU/Linux forky/sid']);
  });
});

describe('attributeId', () => {
  it('tells a fact from a label with the same key', () => {
    // Arrange
    const base = fixture();
    const attributes = attributesOf([{ ...base, labels: { ioengine: 'written by hand' } }]);

    // Act
    const ids = attributes.filter((attribute) => attribute.key === 'ioengine').map(attributeId);

    // Assert
    expect(ids).toEqual(['fact:ioengine', 'label:ioengine']);
  });
});
