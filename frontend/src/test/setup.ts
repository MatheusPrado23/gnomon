import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';

// Testing Library only unmounts automatically when Vitest globals are on; this
// project imports describe/it/expect explicitly, so clean up after each test.
afterEach(() => {
  cleanup();
});
