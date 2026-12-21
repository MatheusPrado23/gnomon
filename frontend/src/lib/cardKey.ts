// Mirrors cardKeyPattern in internal/domain/card.go (RN-01). It only gives
// immediate feedback in the UI: the backend stays the authority.
const CARD_KEY_PATTERN = /^[A-Z][A-Z0-9_]{1,9}-[1-9][0-9]{0,8}$/;

/**
 * normalizeCardKey trims and upper-cases raw and returns it when it is a valid
 * card key such as "PROJ-123", or null otherwise.
 */
export function normalizeCardKey(raw: string): string | null {
  const normalized = raw.trim().toUpperCase();
  return CARD_KEY_PATTERN.test(normalized) ? normalized : null;
}
