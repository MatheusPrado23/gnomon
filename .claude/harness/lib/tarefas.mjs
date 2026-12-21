import fs from 'node:fs';
import path from 'node:path';
import { DIR_TAREFAS, normalizar } from './projeto.mjs';

export const STATUS = ['pendente', 'vermelho', 'verde', 'concluida'];
export const STATUS_ATIVOS = ['vermelho', 'verde'];
const ARQUIVO_TAREFA = /^(T\d{2})-[a-z0-9-]+\.md$/;
const LINHA_CAMPO = /^- \*\*(.+?):\*\*\s*(.*)$/;
const LINHA_ARQUIVO = /^- `([^`]+)`/;
const LINHA_TESTE = /^- \[(go|ts)\] `([^`]+)` `([^`]+)`(?:\s+—\s+(.*))?$/;

function simNao(valor, campo, erros) {
  const v = normalizar(valor);
  if (v === 'sim') return true;
  if (v === 'nao') return false;
  erros.push(`campo "${campo}" deve ser "sim" ou "não" (veio "${valor}")`);
  return false;
}

export function parseTarefa(texto, arquivo = '') {
  const erros = [];
  const linhas = texto.split(/\r?\n/);
  const tarefa = {
    id: null,
    titulo: '',
    arquivo,
    status: null,
    depende: [],
    tdd: true,
    validacaoManual: false,
    shellLiberado: false,
    arquivos: [],
    testes: [],
    secoes: {},
    erros,
  };

  const m = ARQUIVO_TAREFA.exec(path.basename(arquivo));
  if (m) tarefa.id = m[1];
  else if (arquivo) erros.push(`nome de arquivo fora do padrão Tnn-slug.md: ${path.basename(arquivo)}`);

  const campos = {};
  let secao = null;
  for (const linha of linhas) {
    if (linha.startsWith('# ') && !tarefa.titulo) {
      tarefa.titulo = linha.slice(2).trim();
      continue;
    }
    if (linha.startsWith('## ')) {
      secao = normalizar(linha.slice(3));
      tarefa.secoes[secao] = [];
      continue;
    }
    if (secao === null) {
      const c = LINHA_CAMPO.exec(linha);
      if (c) campos[normalizar(c[1])] = c[2].trim();
      continue;
    }
    tarefa.secoes[secao].push(linha);
    if (secao === 'arquivos permitidos') {
      const a = LINHA_ARQUIVO.exec(linha);
      if (a) tarefa.arquivos.push(a[1]);
    } else if (secao === 'testes obrigatorios') {
      const t = LINHA_TESTE.exec(linha.trim());
      if (t) tarefa.testes.push({ tipo: t[1], alvo: t[2], nome: t[3], descricao: t[4] ?? '' });
      else if (linha.trim().startsWith('- ')) erros.push(`linha de teste fora do formato: ${linha.trim()}`);
    }
  }

  if (tarefa.id && !tarefa.titulo.startsWith(tarefa.id)) {
    erros.push(`o título deve começar com o id ${tarefa.id}`);
  }

  const status = normalizar(campos['status']);
  if (!STATUS.includes(status)) erros.push(`status inválido: "${campos['status'] ?? ''}"`);
  tarefa.status = status;

  const dep = campos['depende de'] ?? '';
  tarefa.depende = (dep.match(/T\d{2}/g) ?? []);
  if (!('depende de' in campos)) erros.push('campo "Depende de" ausente');

  for (const [campo, chave] of [['TDD', 'tdd'], ['Validação manual', 'validacao manual']]) {
    if (!(chave in campos)) erros.push(`campo "${campo}" ausente`);
  }
  tarefa.tdd = simNao(campos['tdd'] ?? 'sim', 'TDD', erros);
  tarefa.validacaoManual = simNao(campos['validacao manual'] ?? 'nao', 'Validação manual', erros);

  const shell = normalizar(campos['shell de arquivos'] ?? 'bloqueado');
  if (!['bloqueado', 'liberado'].includes(shell)) erros.push(`"Shell de arquivos" deve ser bloqueado ou liberado`);
  tarefa.shellLiberado = shell === 'liberado';

  for (const obrigatoria of ['objetivo', 'arquivos permitidos', 'testes obrigatorios', 'criterios de aceite', 'fora de escopo', 'registro']) {
    if (!(obrigatoria in tarefa.secoes)) erros.push(`seção "## ${obrigatoria}" ausente`);
  }
  if (tarefa.arquivos.length === 0 && tarefa.validacaoManual === false) {
    erros.push('"Arquivos permitidos" está vazio');
  }
  if (tarefa.tdd && tarefa.testes.length === 0) erros.push('tarefa com TDD precisa de testes obrigatórios');

  return tarefa;
}

export function listarTarefas(dir = DIR_TAREFAS) {
  if (!fs.existsSync(dir)) return [];
  return fs
    .readdirSync(dir)
    .filter((n) => /^T\d{2}-.*\.md$/.test(n))
    .sort()
    .map((n) => {
      const arquivo = path.join(dir, n);
      return parseTarefa(fs.readFileSync(arquivo, 'utf8'), arquivo);
    });
}

export function tarefasAtivas(tarefas) {
  return tarefas.filter((t) => STATUS_ATIVOS.includes(t.status));
}

export function tarefaAtiva(tarefas) {
  return tarefasAtivas(tarefas)[0] ?? null;
}

export function porId(tarefas, id) {
  return tarefas.find((t) => t.id === String(id).toUpperCase()) ?? null;
}

export function dependenciasPendentes(tarefa, tarefas) {
  return tarefa.depende.filter((d) => porId(tarefas, d)?.status !== 'concluida');
}

export function proximaDisponivel(tarefas) {
  return tarefas.find((t) => t.status === 'pendente' && dependenciasPendentes(t, tarefas).length === 0) ?? null;
}

export function atualizarStatus(tarefa, novo) {
  const texto = fs.readFileSync(tarefa.arquivo, 'utf8');
  const atualizado = texto.replace(/^- \*\*Status:\*\*.*$/m, `- **Status:** ${novo}`);
  fs.writeFileSync(tarefa.arquivo, atualizado);
  tarefa.status = novo;
}

export function registrar(tarefa, linha) {
  let texto = fs.readFileSync(tarefa.arquivo, 'utf8');
  if (!texto.endsWith('\n')) texto += '\n';
  texto += `- ${linha}\n`;
  fs.writeFileSync(tarefa.arquivo, texto);
}
