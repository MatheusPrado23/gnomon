import { describe, expect, it } from 'vitest';
import { normalizeCardKey } from './cardKey';

// RN-01: mirrors domain.ParseCardKey (trim + upper case, then
// ^[A-Z][A-Z0-9_]{1,9}-[1-9][0-9]{0,8}$). The backend stays the authority.

describe('normalizeCardKey', () => {
  it('normalizeCardKey normaliza caixa e espaços', () => {
    const cases: Array<[string, string]> = [
      ['  proj-123 ', 'PROJ-123'],
      ['  proj-123 \t', 'PROJ-123'],
      ['Proj-123', 'PROJ-123'],
      ['\nab_c-9\r\n', 'AB_C-9'],
      ['a1_b-42', 'A1_B-42'],
    ];

    for (const [raw, want] of cases) {
      expect(normalizeCardKey(raw), JSON.stringify(raw)).toBe(want);
    }
  });

  it('normalizeCardKey aceita os formatos válidos do backend', () => {
    const valid = ['PROJ-1', 'AB-123', 'A1_B-42', 'ABCDEFGHIJ-999999999', 'AB_-7', 'A9-1000000'];

    for (const raw of valid) {
      expect(normalizeCardKey(raw), raw).toBe(raw);
    }
  });

  it('normalizeCardKey rejeita formatos inválidos', () => {
    // Same invalid cases as TestParseCardKey_InvalidKeys (T03).
    const invalid: Array<[string, string]> = [
      ['', 'empty'],
      ['   ', 'only spaces'],
      ['PROJ', 'no hyphen nor number'],
      ['PROJ-', 'no number'],
      ['-123', 'no project'],
      ['123-45', 'project starts with a digit'],
      ['P-1', 'project shorter than 2 characters'],
      ['PROJ-0', 'number is zero'],
      ['PROJ-01', 'number has a leading zero'],
      ['PROJ 123', 'space instead of hyphen'],
      ['PROJ-12a', 'letter in the number'],
      ['ABCDEFGHIJK-1', 'project longer than 10 characters'],
      ['PRÓJ-1', 'non-ASCII letter'],
      ['PROJ-1234567890', 'number longer than 9 digits'],
      ['_PROJ-1', 'project starts with an underscore'],
      ['PR-OJ-1', 'more than one hyphen'],
      ['PROJ--1', 'double hyphen'],
      ['PROJ-1 2', 'inner space'],
      ['PROJ_1', 'underscore instead of hyphen'],
    ];

    for (const [raw, reason] of invalid) {
      expect(normalizeCardKey(raw), `${JSON.stringify(raw)} (${reason})`).toBeNull();
    }
  });
});
