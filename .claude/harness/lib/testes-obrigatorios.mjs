// Executa os testes obrigatórios de uma tarefa e devolve o estado de cada um.
// Estados: passou | falhou | pulado | ausente | nao-executado | sem-ferramenta
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { RAIZ } from './projeto.mjs';
import { executar, temComando } from './execucao.mjs';

function escaparRegex(s) {
  return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function testeGoExiste(pacote, nome) {
  const dir = path.join(RAIZ, pacote);
  if (!fs.existsSync(dir)) return false;
  const re = new RegExp(`func\\s+${escaparRegex(nome)}\\s*\\(\\s*\\w+\\s+\\*testing\\.T\\s*\\)`);
  return fs
    .readdirSync(dir)
    .filter((n) => n.endsWith('_test.go'))
    .some((n) => re.test(fs.readFileSync(path.join(dir, n), 'utf8')));
}

function testeTsExiste(arquivo, nome) {
  const abs = path.join(RAIZ, arquivo);
  return fs.existsSync(abs) && fs.readFileSync(abs, 'utf8').includes(nome);
}

function executarGo(testes) {
  const resultados = [];
  let saidaTotal = '';
  if (testes.length === 0) return { resultados, saida: '' };
  if (!temComando('go')) {
    return {
      resultados: testes.map((t) => ({ ...t, estado: 'sem-ferramenta' })),
      saida: 'Go não encontrado no PATH.',
    };
  }
  const porPacote = new Map();
  for (const t of testes) {
    if (!porPacote.has(t.alvo)) porPacote.set(t.alvo, []);
    porPacote.get(t.alvo).push(t);
  }
  for (const [pacote, lista] of porPacote) {
    const presentes = lista.filter((t) => testeGoExiste(pacote, t.nome));
    for (const t of lista) if (!presentes.includes(t)) resultados.push({ ...t, estado: 'ausente' });
    if (presentes.length === 0) continue;
    const filtro = `^(${presentes.map((t) => escaparRegex(t.nome)).join('|')})$`;
    const r = executar('go', ['test', '-count=1', '-v', '-run', filtro, `./${pacote}`]);
    saidaTotal += `$ go test -run '${filtro}' ./${pacote}\n${r.saida}\n`;
    for (const t of presentes) {
      const m = new RegExp(`^--- (PASS|FAIL|SKIP): ${escaparRegex(t.nome)} `, 'm').exec(r.saida);
      let estado;
      if (m) estado = { PASS: 'passou', FAIL: 'falhou', SKIP: 'pulado' }[m[1]];
      else estado = r.ok ? 'nao-executado' : 'falhou'; // erro de compilação conta como falha
      resultados.push({ ...t, estado });
    }
  }
  return { resultados, saida: saidaTotal };
}

function executarTs(testes) {
  const resultados = [];
  if (testes.length === 0) return { resultados, saida: '' };
  const dirFront = path.join(RAIZ, 'frontend');
  if (!fs.existsSync(path.join(dirFront, 'node_modules'))) {
    return {
      resultados: testes.map((t) => ({ ...t, estado: 'sem-ferramenta' })),
      saida: 'frontend/node_modules não existe: rode `npm install` em frontend/.',
    };
  }
  const presentes = testes.filter((t) => testeTsExiste(t.alvo, t.nome));
  for (const t of testes) if (!presentes.includes(t)) resultados.push({ ...t, estado: 'ausente' });
  if (presentes.length === 0) return { resultados, saida: '' };

  const arquivos = [...new Set(presentes.map((t) => t.alvo.replace(/^frontend\//, '')))];
  const relatorio = path.join(os.tmpdir(), `vitest-obrigatorios-${process.pid}-${Date.now()}.json`);
  const r = executar('npx', ['--no-install', 'vitest', 'run', ...arquivos, '--reporter=json', `--outputFile=${relatorio}`], { cwd: dirFront });
  let json = null;
  try {
    json = JSON.parse(fs.readFileSync(relatorio, 'utf8'));
    fs.rmSync(relatorio, { force: true });
  } catch {
    json = null;
  }
  const asserts = (json?.testResults ?? []).flatMap((arq) =>
    (arq.assertionResults ?? []).map((a) => ({ ...a, arquivo: arq.name ?? '' })),
  );
  for (const t of presentes) {
    const alvoAbs = path.join(RAIZ, t.alvo);
    const achado = asserts.find(
      (a) =>
        path.resolve(a.arquivo) === alvoAbs &&
        (a.title === t.nome || a.fullName === t.nome || String(a.fullName).endsWith(` ${t.nome}`)),
    );
    let estado;
    if (achado) {
      estado = achado.status === 'passed' ? 'passou' : achado.status === 'failed' ? 'falhou' : 'pulado';
    } else {
      estado = r.ok ? 'nao-executado' : 'falhou'; // arquivo que não carrega conta como falha
    }
    resultados.push({ ...t, estado });
  }
  return { resultados, saida: `$ vitest run ${arquivos.join(' ')}\n${r.saida}` };
}

export function executarTestesObrigatorios(tarefa) {
  const go = executarGo(tarefa.testes.filter((t) => t.tipo === 'go'));
  const ts = executarTs(tarefa.testes.filter((t) => t.tipo === 'ts'));
  const ordem = new Map(tarefa.testes.map((t, i) => [`${t.tipo}|${t.alvo}|${t.nome}`, i]));
  const resultados = [...go.resultados, ...ts.resultados].sort(
    (a, b) => ordem.get(`${a.tipo}|${a.alvo}|${a.nome}`) - ordem.get(`${b.tipo}|${b.alvo}|${b.nome}`),
  );
  return { resultados, saida: [go.saida, ts.saida].filter(Boolean).join('\n') };
}

export function formatarResultados(resultados) {
  const icone = { passou: '✔', falhou: '✘', pulado: '↷', ausente: '∅', 'nao-executado': '?', 'sem-ferramenta': '⚠' };
  return resultados.map((r) => `  ${icone[r.estado] ?? '?'} [${r.tipo}] ${r.alvo} ${r.nome} — ${r.estado}`).join('\n');
}
