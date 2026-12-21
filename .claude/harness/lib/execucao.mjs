import { spawnSync } from 'node:child_process';
import { RAIZ } from './projeto.mjs';

const WINDOWS = process.platform === 'win32';
// npm/npx são scripts .cmd no Windows e precisam de shell.
const PRECISA_SHELL = new Set(['npm', 'npx']);

export function executar(cmd, args = [], opcoes = {}) {
  const r = spawnSync(cmd, args, {
    cwd: opcoes.cwd ?? RAIZ,
    env: { ...process.env, ...(opcoes.env ?? {}) },
    encoding: 'utf8',
    shell: WINDOWS && PRECISA_SHELL.has(cmd),
    maxBuffer: 64 * 1024 * 1024,
    timeout: opcoes.timeoutMs ?? 10 * 60 * 1000,
  });
  const ausente = r.error?.code === 'ENOENT';
  return {
    ok: !r.error && r.status === 0,
    codigo: r.status,
    ausente,
    saida: `${r.stdout ?? ''}${r.stderr ?? ''}${r.error && !ausente ? String(r.error) : ''}`,
  };
}

const cacheComando = new Map();

export function temComando(cmd, args = ['version']) {
  if (!cacheComando.has(cmd)) {
    const r = executar(cmd, args, { timeoutMs: 30_000 });
    cacheComando.set(cmd, !r.ausente);
  }
  return cacheComando.get(cmd);
}

export function cauda(texto, linhas = 40) {
  const todas = String(texto).trimEnd().split(/\r?\n/);
  return todas.slice(-linhas).join('\n');
}
