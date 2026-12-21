import { test } from 'node:test';
import assert from 'node:assert/strict';
import { casaGlob } from '../lib/glob.mjs';

test('* não atravessa diretórios', () => {
  assert.ok(casaGlob('internal/domain/timer.go', 'internal/domain/*.go'));
  assert.ok(!casaGlob('internal/domain/sub/timer.go', 'internal/domain/*.go'));
});

test('** atravessa diretórios e **/ aceita zero diretórios', () => {
  assert.ok(casaGlob('build/windows/icon.ico', 'build/**'));
  assert.ok(casaGlob('frontend/node_modules/x/y.js', '**/node_modules/**'));
  assert.ok(casaGlob('node_modules/x.js', '**/node_modules/**'));
  assert.ok(casaGlob('apontador.db', '**/*.db'));
});

test('{a,b} aceita alternativas', () => {
  assert.ok(casaGlob('frontend/src/hooks/useX.ts', 'frontend/src/hooks/*.{ts,tsx}'));
  assert.ok(casaGlob('frontend/src/hooks/useX.test.tsx', 'frontend/src/hooks/*.{ts,tsx}'));
  assert.ok(!casaGlob('frontend/src/hooks/useX.js', 'frontend/src/hooks/*.{ts,tsx}'));
});

test('ponto é literal', () => {
  assert.ok(!casaGlob('mainxgo', 'main.go'));
  assert.ok(casaGlob('frontend/tsconfig.node.json', 'frontend/tsconfig*.json'));
});
