// What describes a run besides its results: the facts that diskbench
// recorded, and the labels that its user gave it. The run details list
// them, and a comparison tells its runs apart by them. Everything here
// is pure, so it is tested without a DOM.
import * as format from '../format';
import type { RunIndex } from './access';
import {
  FactCPU,
  FactDevice,
  FactDisk,
  FactFilesystem,
  FactFio,
  FactHost,
  FactIOEngine,
  FactKernel,
  FactMemory,
  FactOS,
  FactProfile,
  FactRampTime,
  FactRuntime,
  FactSettleTime,
  FactSize,
  FactTarget,
  type RunModel,
} from './generated';

/**
 * - record: reports how a run went. Runs always differ in it, so it never
 *   counts as a difference.
 * - setting: what the run was configured with.
 * - detected: what diskbench found on the host. A label with the same key
 *   says what the user knows instead.
 * - label: a label of the user that matches no fact.
 */
export type AttributeKind = 'record' | 'setting' | 'detected' | 'label';

/** One thing that describes every run, with one value per run. */
export interface Attribute {
  /** The fact key or the label key; empty for a record. */
  readonly key: string;
  readonly title: string;
  readonly kind: AttributeKind;
  /** What diskbench recorded, or the value of the label; empty where a run has none. */
  readonly values: readonly string[];
  /** For a detected fact: the label of each run with the key of the fact; empty without one. */
  readonly stated: readonly string[];
}

interface Fact {
  readonly key: string;
  readonly title: string;
  readonly kind: Exclude<AttributeKind, 'label'>;
  readonly read: (run: RunModel) => string;
}

const describeDisks = (run: RunModel): string =>
  run.target.disks
    .map((disk) =>
      [
        disk.name,
        disk.model,
        disk.firmware && `firmware ${disk.firmware}`,
        disk.transport,
        format.bytes(disk.sizeBytes),
        disk.rotational ? 'rotational' : 'non-rotational',
        disk.scheduler && `scheduler ${disk.scheduler}`,
        disk.writeCache,
        disk.discard ? 'discard' : 'no discard',
      ]
        .filter(Boolean)
        .join(', '),
    )
    .join('; ');

const describeRuntimes = (run: RunModel): string =>
  Object.entries(run.profile.runtimes)
    .map(([name, value]) => `${name} ${value}`)
    .join(', ');

// The order is the order of the rows in the run details.
const facts: readonly Fact[] = [
  { key: '', title: 'Status', kind: 'record', read: (run) => run.status },
  { key: '', title: 'Started', kind: 'record', read: (run) => run.startedAt },
  { key: '', title: 'Duration', kind: 'record', read: (run) => format.duration(run.durationS) },
  { key: FactProfile, title: 'Profile', kind: 'setting', read: (run) => run.profile.name },
  { key: FactSize, title: 'Working set', kind: 'setting', read: (run) => format.bytes(run.profile.sizeBytes) },
  { key: FactRuntime, title: 'Runtimes', kind: 'setting', read: describeRuntimes },
  { key: FactRampTime, title: 'Ramp-up', kind: 'setting', read: (run) => run.profile.rampTime },
  { key: FactSettleTime, title: 'Settle time', kind: 'setting', read: (run) => run.profile.settleTime },
  { key: FactIOEngine, title: 'I/O engine', kind: 'setting', read: (run) => run.ioengine },
  { key: FactTarget, title: 'Target', kind: 'setting', read: (run) => `${run.target.path} (${run.target.kind})` },
  {
    key: FactFilesystem,
    title: 'Filesystem',
    kind: 'detected',
    read: (run) => (run.target.fsType ? `${run.target.fsType}, ${run.target.mountOptions}` : ''),
  },
  {
    key: FactDevice,
    title: 'Block device',
    kind: 'detected',
    read: (run) => run.target.device || 'none resolved',
  },
  { key: FactDisk, title: 'Disks', kind: 'detected', read: describeDisks },
  { key: FactHost, title: 'Host', kind: 'detected', read: (run) => run.system.hostname },
  { key: FactOS, title: 'Operating system', kind: 'detected', read: (run) => run.system.os },
  { key: FactKernel, title: 'Kernel', kind: 'detected', read: (run) => run.system.kernel },
  {
    key: FactCPU,
    title: 'CPU',
    kind: 'detected',
    read: (run) => `${run.system.cpuModel} (${run.system.cpus} CPUs)`,
  },
  { key: FactMemory, title: 'Memory', kind: 'detected', read: (run) => format.bytes(run.system.memoryBytes) },
  { key: FactFio, title: 'fio', kind: 'detected', read: (run) => run.system.fioVersion },
];

const detectedKeys: ReadonlySet<string> = new Set(
  facts.filter((fact) => fact.kind === 'detected').map((fact) => fact.key),
);

// Labels come from a file, so a key may be any string. Only own
// properties count, never what an object inherits.
const labelOf = (run: RunModel, key: string): string => (Object.hasOwn(run.labels, key) ? (run.labels[key] ?? '') : '');

/**
 * Describes the runs: every fact in a fixed order, then the labels that
 * match no detected fact, sorted by key.
 */
export function attributesOf(runs: readonly RunModel[]): Attribute[] {
  const described = facts.map(
    (fact): Attribute => ({
      key: fact.key,
      title: fact.title,
      kind: fact.kind,
      values: runs.map(fact.read),
      stated: runs.map((run) => (fact.kind === 'detected' ? labelOf(run, fact.key) : '')),
    }),
  );
  const labelKeys = [...new Set(runs.flatMap((run) => Object.keys(run.labels)))]
    .filter((key) => !detectedKeys.has(key))
    .sort();
  const labels = labelKeys.map(
    (key): Attribute => ({
      key,
      title: key,
      kind: 'label',
      values: runs.map((run) => labelOf(run, key)),
      stated: runs.map(() => ''),
    }),
  );
  return [...described, ...labels];
}

/** Whether the given runs differ in an attribute: in what was recorded, or in what a label says. */
export function differsAmong(attribute: Attribute, runs: readonly RunIndex[]): boolean {
  if (attribute.kind === 'record') {
    return false;
  }
  const seen = new Set(runs.map((run) => JSON.stringify([attribute.values[run] ?? '', attribute.stated[run] ?? ''])));
  return seen.size > 1;
}

/** Names an attribute inside a sentence: a fact by its title, a label as "label KEY". */
export const nameInText = (attribute: Attribute): string =>
  attribute.kind === 'label' ? `label ${attribute.key}` : attribute.title;

/** The attributes that the given runs differ in. */
export const differencesAmong = (attributes: readonly Attribute[], runs: readonly RunIndex[]): Attribute[] =>
  attributes.filter((attribute) => differsAmong(attribute, runs));

/** Identifies an attribute among those of a page. A fact and a label may share a key, so the kind is part of it. */
export const attributeId = (attribute: Attribute): string =>
  `${attribute.kind === 'label' ? 'label' : 'fact'}:${attribute.key}`;

/**
 * What the page calls each run when it names runs by an attribute. A run
 * is called by what its label says, else by what diskbench recorded. A
 * run without either keeps its name. Runs that share a value add their
 * name in brackets, so that two runs never look the same.
 */
export function namesBy(attribute: Attribute, names: readonly string[]): string[] {
  const texts = names.map((_, run) => attribute.stated[run] || attribute.values[run] || '');
  return names.map((name, run) => {
    const text = texts[run];
    if (!text) {
      return name;
    }
    const isShared = texts.filter((other) => other === text).length > 1;
    return isShared ? `${text} (${name})` : text;
  });
}
