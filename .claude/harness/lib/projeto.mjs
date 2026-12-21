import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

// .claude/harness/lib/projeto.mjs -> raiz do repositório (três níveis acima)
export const RAIZ = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..', '..');
export const DIR_HARNESS = path.join(RAIZ, '.claude', 'harness');
export const DIR_TAREFAS = path.join(RAIZ, 'docs', 'tarefas');
export const CLI_TAREFA = 'node .claude/harness/tarefa.mjs';
export const CLI_VERIFICAR = 'node .claude/harness/verificar.mjs';

// Caminho relativo à raiz, com `/`. Retorna null quando o arquivo está fora do projeto.
export function caminhoRelativo(caminho, raiz = RAIZ) {
  if (!caminho) return null;
  const absoluto = path.resolve(raiz, caminho);
  const rel = path.relative(raiz, absoluto);
  if (rel === '' || rel.startsWith('..') || path.isAbsolute(rel)) return null;
  return rel.split(path.sep).join('/');
}

export function lerJSON(arquivo) {
  return JSON.parse(fs.readFileSync(arquivo, 'utf8'));
}

export function carregarEstrutura(raiz = RAIZ) {
  return lerJSON(path.join(raiz, '.claude', 'harness', 'estrutura.json'));
}

export function existe(rel, raiz = RAIZ) {
  return fs.existsSync(path.join(raiz, rel));
}

export function normalizar(texto) {
  return String(texto ?? '')
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()
    .trim();
}

export function ehArquivoDeTeste(rel) {
  return (
    /_test\.go$/.test(rel) ||
    /\.test\.tsx?$/.test(rel) ||
    rel.startsWith('frontend/src/test/')
  );
}

export function agora() {
  const d = new Date();
  const p = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
}

// Lê todo o stdin (entrada JSON dos hooks).
export function lerEntradaHook() {
  try {
    const texto = fs.readFileSync(0, 'utf8');
    return texto.trim() ? JSON.parse(texto) : {};
  } catch {
    return {};
  }
}
