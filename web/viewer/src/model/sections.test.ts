import { describe, expect, it } from 'vitest';
import { currentSection } from './sections';

describe('currentSection', () => {
  const threshold = 96;

  it('picks the last section whose top has scrolled above the threshold', () => {
    // Arrange
    const tops = [-900, -40, 80, 700];

    // Act
    const current = currentSection(tops, threshold, false);

    // Assert
    expect(current).toBe(2);
  });

  it('picks the first section before the reader reaches any', () => {
    // Arrange
    const tops = [300, 1200, 2400];

    // Act
    const current = currentSection(tops, threshold, false);

    // Assert
    expect(current).toBe(0);
  });

  it('picks the last section at the end of the page, even if it never reached the threshold', () => {
    // Arrange
    const tops = [-2000, -600, 400];

    // Act
    const current = currentSection(tops, threshold, true);

    // Assert
    expect(current).toBe(2);
  });

  it('skips sections that the page has not drawn yet', () => {
    // Arrange
    const tops = [-200, Number.POSITIVE_INFINITY, Number.POSITIVE_INFINITY];

    // Act
    const current = currentSection(tops, threshold, false);

    // Assert
    expect(current).toBe(0);
  });

  it('picks the first section of a page without sections', () => {
    // Act
    const current = currentSection([], threshold, true);

    // Assert
    expect(current).toBe(0);
  });
});
