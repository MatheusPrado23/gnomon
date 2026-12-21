#!/usr/bin/env node
// SessionStart: injeta no contexto o estado da tarefa ativa (stdout vira contexto do Claude).
import { CLI_TAREFA } from '../lib/projeto.mjs';
import { listarTarefas, tarefasAtivas, proximaDisponivel } from '../lib/tarefas.mjs';

try {
  const tarefas = listarTarefas();
  const ativas = tarefasAtivas(tarefas);
  const linhas = [
    '[harness] Projeto com tarefas travadas e TDD obrigatório (ver CLAUDE.md).',
    'Documentos (CLAUDE.md, README.md, docs/**, inclusive tarefas): só com ordem explícita do usuário (CLAUDE.md §3.1).',
  ];
  if (ativas.length === 1) {
    const t = ativas[0];
    linhas.push(`Tarefa ativa: ${t.titulo} — fase ${t.status}. Detalhes: \`${CLI_TAREFA} atual\`.`);
  } else if (ativas.length > 1) {
    linhas.push(`ATENÇÃO: mais de uma tarefa ativa (${ativas.map((t) => t.id).join(', ')}). Avise o usuário.`);
  } else {
    const prox = proximaDisponivel(tarefas);
    linhas.push(
      prox
        ? `Nenhuma tarefa ativa. Próxima disponível: ${prox.titulo}. Só inicie quando o usuário pedir.`
        : 'Nenhuma tarefa ativa nem disponível.',
    );
  }
  const erros = tarefas.filter((t) => t.erros.length);
  if (erros.length) linhas.push(`ATENÇÃO: ${erros.length} tarefa(s) com erro de formato. Rode \`${CLI_TAREFA} status\`.`);
  process.stdout.write(linhas.join('\n') + '\n');
} catch (e) {
  process.stdout.write(`[harness] não foi possível ler docs/tarefas: ${e?.message ?? e}\n`);
}
process.exit(0);
