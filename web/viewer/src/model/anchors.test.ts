import { describe, expect, it } from 'vitest';
import { anchorsOf } from './anchors';

describe('anchorsOf', () => {
  it('names a category and its test cards after their titles', () => {
    // Arrange
    const categories = [{ id: 'random', title: 'Random performance', tests: ['random/randwrite-4k-qd32'] }];
    const tests = [{ id: 'random/randwrite-4k-qd32', title: '4 KiB random write, QD32' }];

    // Act
    const anchors = anchorsOf(categories, tests);

    // Assert
    expect(anchors.categories.get('random')).toBe('random-performance');
    expect(anchors.tests.get('random/randwrite-4k-qd32')).toBe('random-performance--4-kib-random-write-qd32');
    expect([...anchors.cards]).toEqual(['random-performance--4-kib-random-write-qd32']);
  });

  it('keeps the letters of any script and drops the punctuation', () => {
    // Arrange
    const categories = [{ id: 'mixed', title: 'Gemischte Last', tests: ['mixed/rw'] }];
    const tests = [{ id: 'mixed/rw', title: 'Größe 70/30 (µs)' }];

    // Act
    const anchors = anchorsOf(categories, tests);

    // Assert
    expect(anchors.tests.get('mixed/rw')).toBe('gemischte-last--größe-70-30-μs');
  });

  it('falls back to the id when a title has no letters or digits', () => {
    // Arrange
    const categories = [{ id: 'random', title: '', tests: ['random/randread-4k'] }];
    const tests = [{ id: 'random/randread-4k', title: '…' }];

    // Act
    const anchors = anchorsOf(categories, tests);

    // Assert
    expect(anchors.categories.get('random')).toBe('random');
    expect(anchors.tests.get('random/randread-4k')).toBe('random--random-randread-4k');
  });

  it('numbers the anchors of titles that repeat, in page order', () => {
    // Arrange
    const categories = [{ id: 'latency', title: 'Latency', tests: ['latency/a', 'latency/b', 'latency/c'] }];
    const tests = [
      { id: 'latency/a', title: 'Random read' },
      { id: 'latency/b', title: 'Random read' },
      { id: 'latency/c', title: 'Random read' },
    ];

    // Act
    const anchors = anchorsOf(categories, tests);

    // Assert
    expect(anchors.tests.get('latency/a')).toBe('latency--random-read');
    expect(anchors.tests.get('latency/b')).toBe('latency--random-read-2');
    expect(anchors.tests.get('latency/c')).toBe('latency--random-read-3');
  });

  it('never takes an id that the page gives its other parts', () => {
    // Arrange
    const categories = [{ id: 'summary', title: 'Overview', tests: [] }];

    // Act
    const anchors = anchorsOf(categories, []);

    // Assert
    expect(anchors.categories.get('summary')).toBe('overview-2');
  });

  it('leaves out the tests that the report lacks', () => {
    // Arrange
    const categories = [{ id: 'trim', title: 'Trim and discard', tests: ['trim/blkdiscard'] }];

    // Act
    const anchors = anchorsOf(categories, []);

    // Assert
    expect(anchors.tests.has('trim/blkdiscard')).toBe(false);
    expect(anchors.cards.size).toBe(0);
  });
});
