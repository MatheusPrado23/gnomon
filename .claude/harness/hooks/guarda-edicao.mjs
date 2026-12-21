#!/usr/bin/env node
// PreToolUse (Write|Edit|MultiEdit|NotebookEdit): aplica estrutura travada, escopo da tarefa e fase TDD.
// Em arquivo de tarefa, simula a edição para validar o resultado (formato, Status e Registro).
// Falha fechada: qualquer erro interno bloqueia a edição (exit 2).
import fs from 'node:fs';
import path from 'node:path';
import { RAIZ, caminhoRelativo, carregarEstrutura, lerEntradaHook } from '../lib/projeto.mjs';
import { listarTarefas, tarefasAtivas } from '../lib/tarefas.mjs';
import { conteudoAposEdicao, decidirEdicao, ehArquivoDeTarefa } from '../lib/guardas.mjs';

try {
  const entrada = lerEntradaHook();
  const ti = entrada.tool_input ?? {};
  const rel = caminhoRelativo(ti.file_path ?? ti.notebook_path ?? ti.path);
  let antes = null;
  let depois = null;
  if (ehArquivoDeTarefa(rel)) {
    const abs = path.join(RAIZ, rel);
    antes = fs.existsSync(abs) ? fs.readFileSync(abs, 'utf8') : null;
    depois = conteudoAposEdicao(antes, entrada.tool_name, ti);
  }
  const decisao = decidirEdicao({
    rel,
    estrutura: carregarEstrutura(),
    ativas: tarefasAtivas(listarTarefas()),
    antes,
    depois,
  });
  if (!decisao.permitido) {
    process.stdout.write(
      JSON.stringify({
        hookSpecificOutput: {
          hookEventName: 'PreToolUse',
          permissionDecision: 'deny',
          permissionDecisionReason: `[harness] ${decisao.motivo}`,
        },
      }),
    );
  }
  process.exit(0);
} catch (e) {
  process.stderr.write(`[harness] guarda de edição falhou (bloqueando por segurança): ${e?.stack ?? e}\n`);
  process.exit(2);
}
