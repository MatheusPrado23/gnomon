// Etapas de verificação do projeto. Cada etapa devolve { status: 'ok'|'falha'|'pulada', detalhe }.
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { casaAlgum } from './glob.mjs';
import { RAIZ, carregarEstrutura, existe } from './projeto.mjs';
import { executar, temComando, cauda } from './execucao.mjs';

const ok = (detalhe = '') => ({ status: 'ok', detalhe });
const falha = (detalhe) => ({ status: 'falha', detalhe });
const pulada = (detalhe) => ({ status: 'pulada', detalhe });

function temGo() {
  return existe('go.mod');
}

function exigeGo() {
  if (!temGo()) return pulada('go.mod ainda não existe (T01).');
  if (!temComando('go')) return falha('Go não encontrado no PATH deste ambiente. Instale o Go aqui (WSL/Windows) para rodar a verificação.');
  return null;
}

function modulo() {
  const m = /^module\s+(\S+)/m.exec(fs.readFileSync(path.join(RAIZ, 'go.mod'), 'utf8'));
  return m ? m[1] : null;
}

function temPacotesInternos() {
  const dir = path.join(RAIZ, 'internal');
  if (!fs.existsSync(dir)) return false;
  const pilha = [dir];
  while (pilha.length) {
    const atual = pilha.pop();
    for (const e of fs.readdirSync(atual, { withFileTypes: true })) {
      const p = path.join(atual, e.name);
      if (e.isDirectory()) pilha.push(p);
      else if (e.name.endsWith('.go')) return true;
    }
  }
  return false;
}

// ---------------------------------------------------------------- etapas

export function autotesteHarness() {
  const r = executar(process.execPath, ['--test', '.claude/harness/testes/*.test.mjs']);
  return r.ok ? ok() : falha(cauda(r.saida, 60));
}

export function listarArquivosDoProjeto(estrutura, raiz = RAIZ) {
  const arquivos = [];
  const pilha = [''];
  while (pilha.length) {
    const relDir = pilha.pop();
    const absDir = path.join(raiz, relDir);
    for (const e of fs.readdirSync(absDir, { withFileTypes: true })) {
      const rel = relDir ? `${relDir}/${e.name}` : e.name;
      if (e.isDirectory()) {
        // diretório ignorado inteiro: testamos um arquivo fictício dentro dele
        if (!casaAlgum(`${rel}/x`, estrutura.ignorar)) pilha.push(rel);
      } else if (!casaAlgum(rel, estrutura.ignorar)) {
        arquivos.push(rel);
      }
    }
  }
  return arquivos.sort();
}

export function estruturaTravada() {
  const estrutura = carregarEstrutura();
  const fora = listarArquivosDoProjeto(estrutura).filter((rel) => !casaAlgum(rel, estrutura.permitidos));
  if (fora.length === 0) return ok();
  return falha(
    'Arquivos fora da estrutura travada (docs/estrutura.md):\n' +
      fora.slice(0, 30).map((f) => `  - ${f}`).join('\n') +
      (fora.length > 30 ? `\n  ... e mais ${fora.length - 30}` : ''),
  );
}

export function dependenciasDiretasGo(textoGoMod) {
  const diretas = [];
  let dentro = false;
  for (const linhaBruta of textoGoMod.split(/\r?\n/)) {
    const linha = linhaBruta.trim();
    if (/^require\s*\($/.test(linha)) { dentro = true; continue; }
    if (dentro && linha === ')') { dentro = false; continue; }
    let m = null;
    if (dentro) m = /^(\S+)\s+\S+(.*)$/.exec(linha);
    else m = /^require\s+(\S+)\s+\S+(.*)$/.exec(linha);
    if (m && !/\/\/\s*indirect/.test(m[2])) diretas.push(m[1]);
  }
  return diretas;
}

export function dependencias() {
  const estrutura = carregarEstrutura();
  const problemas = [];
  if (existe('go.mod')) {
    const diretas = dependenciasDiretasGo(fs.readFileSync(path.join(RAIZ, 'go.mod'), 'utf8'));
    for (const d of diretas) {
      if (!estrutura.dependencias.go.some((p) => d === p || d.startsWith(`${p}/`))) {
        problemas.push(`go.mod: ${d}`);
      }
    }
  }
  if (existe('frontend/package.json')) {
    const pkg = JSON.parse(fs.readFileSync(path.join(RAIZ, 'frontend/package.json'), 'utf8'));
    for (const d of [...Object.keys(pkg.dependencies ?? {}), ...Object.keys(pkg.devDependencies ?? {})]) {
      if (!estrutura.dependencias.npm.includes(d)) problemas.push(`frontend/package.json: ${d}`);
    }
  }
  if (problemas.length === 0) return ok();
  return falha('Dependências fora da lista permitida (estrutura.json → dependencias):\n' + problemas.map((p) => `  - ${p}`).join('\n'));
}

export function gofmt() {
  const bloqueio = exigeGo();
  if (bloqueio) return bloqueio;
  const alvos = fs.readdirSync(RAIZ).filter((n) => n.endsWith('.go'));
  if (fs.existsSync(path.join(RAIZ, 'internal'))) alvos.push('internal');
  if (alvos.length === 0) return pulada('nenhum arquivo Go ainda.');
  const r = executar('gofmt', ['-l', ...alvos]);
  if (!r.ok) return falha(cauda(r.saida));
  const arquivos = r.saida.trim();
  return arquivos ? falha(`Arquivos sem gofmt:\n${arquivos}\nRode: gofmt -w <arquivo>`) : ok();
}

export function goVet() {
  const bloqueio = exigeGo();
  if (bloqueio) return bloqueio;
  const saidas = [];
  if (temPacotesInternos()) {
    const linux = executar('go', ['vet', './internal/...']);
    if (!linux.ok) saidas.push(`$ go vet ./internal/...\n${linux.saida}`);
    const win = executar('go', ['vet', './internal/...'], { env: { GOOS: 'windows', GOARCH: 'amd64', CGO_ENABLED: '0' } });
    if (!win.ok) saidas.push(`$ GOOS=windows go vet ./internal/...\n${win.saida}`);
  }
  if (existe('main.go')) {
    garantirDist();
    const raiz = executar('go', ['vet', '.'], { env: { GOOS: 'windows', GOARCH: 'amd64', CGO_ENABLED: '0' } });
    if (!raiz.ok) saidas.push(`$ GOOS=windows go vet .\n${raiz.saida}`);
  }
  return saidas.length ? falha(cauda(saidas.join('\n'), 60)) : ok();
}

export function arquitetura() {
  const bloqueio = exigeGo();
  if (bloqueio) return bloqueio;
  if (!temPacotesInternos()) return pulada('nenhum pacote em internal/ ainda.');
  const estrutura = carregarEstrutura();
  const mod = modulo();
  const formato = '{{.ImportPath}}|{{join .Imports ","}}';
  const pacotes = new Map();
  for (const env of [{}, { GOOS: 'windows', GOARCH: 'amd64', CGO_ENABLED: '0' }]) {
    const r = executar('go', ['list', '-e', '-f', formato, './internal/...'], { env });
    if (!r.ok) return falha(cauda(r.saida));
    for (const linha of r.saida.trim().split(/\r?\n/).filter(Boolean)) {
      const [pkg, imports] = linha.split('|');
      const set = pacotes.get(pkg) ?? new Set();
      for (const i of (imports ?? '').split(',').filter(Boolean)) set.add(i);
      pacotes.set(pkg, set);
    }
  }
  const problemas = [];
  for (const [pkg, imports] of pacotes) {
    const rel = pkg.startsWith(`${mod}/`) ? pkg.slice(mod.length + 1) : pkg;
    const regra = estrutura.arquitetura[rel];
    if (!regra) {
      problemas.push(`${rel}: pacote não previsto na estrutura`);
      continue;
    }
    for (const imp of imports) {
      if (imp.startsWith(`${mod}/`)) {
        const alvo = imp.slice(mod.length + 1);
        if (!regra.internos.includes(alvo)) problemas.push(`${rel} não pode importar ${alvo}`);
      } else if (imp.split('/')[0].includes('.')) {
        if (!regra.externos.some((p) => imp === p || imp.startsWith(`${p}/`))) {
          problemas.push(`${rel} não pode importar ${imp}`);
        }
      }
    }
  }
  return problemas.length ? falha('Violação das regras de dependência (docs/arquitetura.md §3):\n' + problemas.map((p) => `  - ${p}`).join('\n')) : ok();
}

export function goTest({ cobertura }) {
  const bloqueio = exigeGo();
  if (bloqueio) return bloqueio;
  if (!temPacotesInternos()) return pulada('nenhum pacote em internal/ ainda.');
  const r = executar('go', ['test', '-count=1', '-cover', './internal/...']);
  if (!r.ok) return falha(cauda(r.saida, 80));
  const mod = modulo();
  const semTestes = [...r.saida.matchAll(/^\?\s+(\S+)\s+\[no test files\]/gm)].map((m) => m[1].replace(`${mod}/`, ''));
  if (semTestes.length) return falha(`Pacotes sem nenhum teste (proibido pelo TDD):\n${semTestes.map((p) => `  - ${p}`).join('\n')}`);
  if (!cobertura) return ok();
  const estrutura = carregarEstrutura();
  const abaixo = [];
  for (const m of r.saida.matchAll(/^ok\s+(\S+)\s+\S+\s+coverage:\s+([\d.]+)% of statements/gm)) {
    const rel = m[1].replace(`${mod}/`, '');
    const minimo = estrutura.cobertura[rel];
    if (minimo !== undefined && Number(m[2]) < minimo) abaixo.push(`${rel}: ${m[2]}% (mínimo ${minimo}%)`);
  }
  return abaixo.length ? falha(`Cobertura abaixo do mínimo:\n${abaixo.map((a) => `  - ${a}`).join('\n')}`) : ok();
}

function exigeFrontend() {
  if (!existe('frontend/package.json')) return pulada('frontend/package.json ainda não existe (T01).');
  if (!existe('frontend/node_modules')) return falha('frontend/node_modules não existe: rode `npm install` em frontend/.');
  return null;
}

function scriptNpm(nome) {
  const pkg = JSON.parse(fs.readFileSync(path.join(RAIZ, 'frontend/package.json'), 'utf8'));
  return Boolean(pkg.scripts?.[nome]);
}

export function frontTypecheck() {
  const bloqueio = exigeFrontend();
  if (bloqueio) return bloqueio;
  if (!scriptNpm('typecheck')) return falha('script "typecheck" ausente em frontend/package.json (ver T01).');
  const r = executar('npm', ['run', 'typecheck', '--silent'], { cwd: path.join(RAIZ, 'frontend') });
  return r.ok ? ok() : falha(cauda(r.saida, 60));
}

export function frontTest() {
  const bloqueio = exigeFrontend();
  if (bloqueio) return bloqueio;
  if (!scriptNpm('test')) return falha('script "test" ausente em frontend/package.json (ver T01).');
  const r = executar('npm', ['test', '--silent'], { cwd: path.join(RAIZ, 'frontend') });
  return r.ok ? ok() : falha(cauda(r.saida, 80));
}

function garantirDist() {
  // //go:embed all:frontend/dist exige pelo menos um arquivo para compilar.
  const dist = path.join(RAIZ, 'frontend', 'dist');
  if (!fs.existsSync(dist) || fs.readdirSync(dist).length === 0) {
    fs.mkdirSync(dist, { recursive: true });
    fs.writeFileSync(path.join(dist, '.gitkeep'), '');
  }
}

export function buildWindows() {
  const bloqueio = exigeGo();
  if (bloqueio) return bloqueio;
  if (!existe('main.go')) return pulada('main.go ainda não existe.');
  const front = exigeFrontend();
  if (front && front.status === 'falha') return front;
  if (!front) {
    const b = executar('npm', ['run', 'build', '--silent'], { cwd: path.join(RAIZ, 'frontend') });
    if (!b.ok) return falha(`build do frontend falhou:\n${cauda(b.saida, 60)}`);
  }
  garantirDist();
  const saida = path.join(os.tmpdir(), `apontador-verificacao-${process.pid}.exe`);
  const r = executar('go', ['build', '-o', saida, '.'], { env: { GOOS: 'windows', GOARCH: 'amd64', CGO_ENABLED: '0' } });
  fs.rmSync(saida, { force: true });
  return r.ok ? ok() : falha(cauda(r.saida, 60));
}

export function etapas({ rapido = false } = {}) {
  const lista = [
    ['harness', 'autoteste do harness', autotesteHarness],
    ['estrutura', 'estrutura travada', estruturaTravada],
    ['dependencias', 'dependências permitidas', dependencias],
    ['gofmt', 'gofmt', gofmt],
    ['vet', 'go vet (linux + windows)', goVet],
    ['arquitetura', 'regras de dependência entre pacotes', arquitetura],
    ['go-test', rapido ? 'go test' : 'go test + cobertura', () => goTest({ cobertura: !rapido })],
    ['front-typecheck', 'frontend: typecheck', frontTypecheck],
    ['front-test', 'frontend: testes', frontTest],
  ];
  if (!rapido) lista.push(['build-windows', 'build Windows (frontend + go build GOOS=windows)', buildWindows]);
  return lista.map(([id, nome, fn]) => ({ id, nome, fn }));
}

export function rodarVerificacao({ rapido = false, aoProgredir = () => {} } = {}) {
  const resultados = [];
  for (const etapa of etapas({ rapido })) {
    let r;
    try {
      r = etapa.fn();
    } catch (e) {
      r = falha(`erro interno na etapa: ${e?.stack ?? e}`);
    }
    resultados.push({ ...etapa, ...r });
    aoProgredir({ ...etapa, ...r });
  }
  return { ok: resultados.every((r) => r.status !== 'falha'), resultados };
}

export function formatarVerificacao(resultados, { detalhes = true } = {}) {
  const icone = { ok: '✔', falha: '✘', pulada: '–' };
  const linhas = [];
  for (const r of resultados) {
    linhas.push(`${icone[r.status]} ${r.nome}${r.status === 'pulada' ? ` (pulada: ${r.detalhe})` : ''}`);
    if (detalhes && r.status === 'falha') linhas.push(r.detalhe.split('\n').map((l) => `    ${l}`).join('\n'));
  }
  return linhas.join('\n');
}
