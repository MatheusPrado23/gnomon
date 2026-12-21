#!/usr/bin/env node
// Ciclo de vida das tarefas travadas em docs/tarefas.
//
//   status                         lista tarefas e estados
//   atual [--curto]                mostra a tarefa ativa (ou a próxima disponível)
//   iniciar [Tnn]                  pendente -> vermelho (TDD) ou verde (sem TDD)
//   vermelho                       prova que os testes obrigatórios existem e FALHAM -> verde
//   concluir [--aprovado-por-humano]  testes obrigatórios passam + verificação completa -> concluida
//   reabrir Tnn [--fase verde]     (usuário) concluida -> vermelho (padrão) ou verde
import path from 'node:path';
import { CLI_TAREFA, CLI_VERIFICAR, RAIZ, agora } from './lib/projeto.mjs';
import {
  listarTarefas, tarefasAtivas, porId, dependenciasPendentes, proximaDisponivel,
  atualizarStatus, registrar,
} from './lib/tarefas.mjs';
import { executarTestesObrigatorios, formatarResultados } from './lib/testes-obrigatorios.mjs';
import { rodarVerificacao, formatarVerificacao } from './lib/verificacoes.mjs';
import { cauda } from './lib/execucao.mjs';

const [, , comando = 'status', ...resto] = process.argv;
const flags = new Set(resto.filter((a) => a.startsWith('--')));
const argumentos = resto.filter((a) => !a.startsWith('--'));

function sair(msg, codigo = 1) {
  console.log(msg);
  process.exit(codigo);
}

function rel(arquivo) {
  return path.relative(RAIZ, arquivo).split(path.sep).join('/');
}

function validar(tarefas) {
  const comErro = tarefas.filter((t) => t.erros.length);
  if (comErro.length) {
    sair(
      'Tarefas com erro de formato (corrija antes de continuar):\n' +
        comErro.map((t) => `  ${rel(t.arquivo)}:\n${t.erros.map((e) => `    - ${e}`).join('\n')}`).join('\n'),
    );
  }
  const ativas = tarefasAtivas(tarefas);
  if (ativas.length > 1) sair(`Mais de uma tarefa ativa: ${ativas.map((t) => t.id).join(', ')}. Corrija os status em docs/tarefas.`);
  return ativas[0] ?? null;
}

function descrever(t, { curto = false } = {}) {
  const fase = {
    vermelho: `Fase VERMELHO: escreva os testes obrigatórios (só arquivos de teste podem ser editados). Depois: \`${CLI_TAREFA} vermelho\`.`,
    verde: `Fase VERDE: implemente até os testes passarem; refatore com tudo verde. Depois: \`${CLI_TAREFA} concluir\`.`,
  }[t.status] ?? '';
  const linhas = [
    `Tarefa ativa: ${t.titulo}`,
    `Arquivo: ${rel(t.arquivo)}`,
    `Status: ${t.status}${t.tdd ? '' : ' (sem TDD)'}${t.validacaoManual ? ' · exige validação manual do usuário' : ''}${t.shellLiberado ? ' · shell de arquivos liberado' : ''}`,
    fase,
  ];
  if (!curto) {
    linhas.push('', 'Arquivos permitidos:', ...t.arquivos.map((a) => `  - ${a}`));
    if (t.testes.length) {
      linhas.push('', 'Testes obrigatórios:', ...t.testes.map((x) => `  - [${x.tipo}] ${x.alvo} ${x.nome}`));
    }
  }
  return linhas.join('\n');
}

function cmdStatus(tarefas) {
  const ativa = validar(tarefas);
  const prox = proximaDisponivel(tarefas);
  const icone = { pendente: '·', vermelho: '●', verde: '●', concluida: '✔' };
  for (const t of tarefas) {
    const marca = t === ativa ? ' ← ativa' : t === prox && !ativa ? ' ← próxima' : '';
    const deps = t.depende.length ? `  (depende de ${t.depende.join(', ')})` : '';
    console.log(`${icone[t.status] ?? '?'} ${t.status.padEnd(9)} ${t.titulo}${deps}${marca}`);
  }
}

function cmdAtual(tarefas) {
  const ativa = validar(tarefas);
  if (ativa) return console.log(descrever(ativa, { curto: flags.has('--curto') }));
  const prox = proximaDisponivel(tarefas);
  if (prox) {
    return console.log(
      `Nenhuma tarefa ativa. Próxima disponível: ${prox.titulo}\n` +
        `Não inicie por conta própria: o usuário decide quando rodar \`${CLI_TAREFA} iniciar\`.`,
    );
  }
  console.log(tarefas.every((t) => t.status === 'concluida') ? 'Todas as tarefas estão concluídas.' : 'Nenhuma tarefa disponível (dependências pendentes).');
}

function cmdIniciar(tarefas) {
  const ativa = validar(tarefas);
  if (ativa) sair(`Já existe tarefa ativa: ${ativa.id}. Conclua-a antes de iniciar outra.`);
  const alvo = argumentos[0] ? porId(tarefas, argumentos[0]) : proximaDisponivel(tarefas);
  if (!alvo) sair(argumentos[0] ? `Tarefa ${argumentos[0]} não encontrada.` : 'Nenhuma tarefa disponível.');
  if (alvo.status !== 'pendente') sair(`${alvo.id} está "${alvo.status}", não "pendente".`);
  const pend = dependenciasPendentes(alvo, tarefas);
  if (pend.length) sair(`${alvo.id} depende de tarefas não concluídas: ${pend.join(', ')}.`);
  const novo = alvo.tdd ? 'vermelho' : 'verde';
  atualizarStatus(alvo, novo);
  registrar(alvo, `${agora()} — iniciada (fase ${novo})`);
  console.log(descrever(alvo));
}

function cmdVermelho(tarefas) {
  const ativa = validar(tarefas);
  if (!ativa) sair('Nenhuma tarefa ativa.');
  if (ativa.status !== 'vermelho') sair(`${ativa.id} não está na fase vermelho (status: ${ativa.status}).`);
  const { resultados, saida } = executarTestesObrigatorios(ativa);
  if (resultados.some((r) => r.estado === 'sem-ferramenta')) {
    sair(`Não foi possível rodar os testes obrigatórios neste ambiente:\n${saida.trim()}`);
  }
  const ausentes = resultados.filter((r) => r.estado === 'ausente');
  const naoFalharam = resultados.filter((r) => ['passou', 'pulado', 'nao-executado'].includes(r.estado));
  console.log(formatarResultados(resultados));
  if (ausentes.length) {
    sair(`\nTestes obrigatórios ainda não escritos (${ausentes.length}). Escreva todos com os nomes exatos da tarefa.`);
  }
  if (naoFalharam.length) {
    sair(
      '\nEstes testes não falharam antes da implementação, então não provam comportamento novo:\n' +
        naoFalharam.map((r) => `  - ${r.nome} (${r.estado})`).join('\n') +
        '\nAjuste o teste para cobrir o comportamento pedido. Se achar que a tarefa está errada, pare e pergunte ao usuário.' +
        `\n\nSaída:\n${cauda(saida, 40)}`,
    );
  }
  atualizarStatus(ativa, 'verde');
  registrar(ativa, `${agora()} — vermelho confirmado: ${resultados.length} teste(s) obrigatório(s) falhando`);
  console.log(`\nVermelho confirmado. ${ativa.id} está na fase VERDE: implementação liberada nos arquivos permitidos.`);
}

function cmdConcluir(tarefas) {
  const ativa = validar(tarefas);
  if (!ativa) sair('Nenhuma tarefa ativa.');
  if (argumentos[0] && porId(tarefas, argumentos[0]) !== ativa) sair(`A tarefa ativa é ${ativa.id}, não ${argumentos[0]}.`);
  if (ativa.status !== 'verde') sair(`${ativa.id} está na fase ${ativa.status}. Rode \`${CLI_TAREFA} vermelho\` primeiro.`);

  if (ativa.testes.length) {
    console.log('Testes obrigatórios:');
    const { resultados, saida } = executarTestesObrigatorios(ativa);
    if (resultados.some((r) => r.estado === 'sem-ferramenta')) {
      sair(`Não foi possível rodar os testes obrigatórios neste ambiente:\n${saida.trim()}`);
    }
    console.log(formatarResultados(resultados));
    const ruins = resultados.filter((r) => r.estado !== 'passou');
    if (ruins.length) sair(`\n${ruins.length} teste(s) obrigatório(s) não passaram.\n\nSaída:\n${cauda(saida, 60)}`);
  }

  console.log('\nVerificação completa:');
  const { ok, resultados } = rodarVerificacao({ rapido: false, aoProgredir: (r) => console.log(formatarVerificacao([r])) });
  if (!ok) sair(`\nVerificação falhou: ${resultados.filter((r) => r.status === 'falha').map((r) => r.id).join(', ')}.`);

  if (ativa.validacaoManual && !flags.has('--aprovado-por-humano')) {
    registrar(ativa, `${agora()} — verificação automática ok; aguardando validação manual do usuário`);
    sair(
      `\nVerificação automática OK. ${ativa.id} exige validação manual (veja "Critérios de aceite").\n` +
        `O usuário confirma rodando: ${CLI_TAREFA} concluir --aprovado-por-humano`,
      0,
    );
  }
  atualizarStatus(ativa, 'concluida');
  registrar(ativa, `${agora()} — concluída${flags.has('--aprovado-por-humano') ? ' (validação manual aprovada pelo usuário)' : ''}; verificação completa ok`);
  console.log(`\n${ativa.id} concluída. Pare aqui e reporte ao usuário; não inicie a próxima tarefa sem ele pedir.`);
}

function cmdReabrir(tarefas) {
  const ativa = validar(tarefas);
  if (ativa) sair(`Já existe tarefa ativa: ${ativa.id}.`);
  const alvo = porId(tarefas, argumentos[0] ?? '');
  if (!alvo) sair('Informe a tarefa: reabrir Tnn');
  if (alvo.status !== 'concluida') sair(`${alvo.id} não está concluída.`);
  const fase = flags.has('--fase') && argumentos[1] === 'verde' ? 'verde' : alvo.tdd ? 'vermelho' : 'verde';
  atualizarStatus(alvo, fase);
  registrar(alvo, `${agora()} — reaberta pelo usuário (fase ${fase})`);
  console.log(descrever(alvo));
}

const comandos = {
  status: cmdStatus,
  atual: cmdAtual,
  iniciar: cmdIniciar,
  vermelho: cmdVermelho,
  concluir: cmdConcluir,
  reabrir: cmdReabrir,
};

if (!comandos[comando]) {
  sair(`Comando desconhecido: ${comando}\nUso: ${CLI_TAREFA} status|atual|iniciar [Tnn]|vermelho|concluir|reabrir Tnn\nVerificação: ${CLI_VERIFICAR} [--rapido]`);
}
comandos[comando](listarTarefas());
