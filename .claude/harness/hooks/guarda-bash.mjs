#!/usr/bin/env node
// PreToolUse (Bash): impede contornar as guardas pelo shell, instalar dependências fora da lista
// e rodar comandos exclusivos do usuário. É um trilho, não um cofre: complementa o CLAUDE.md.
import { carregarEstrutura, lerEntradaHook } from '../lib/projeto.mjs';
import { listarTarefas, tarefasAtivas } from '../lib/tarefas.mjs';
import { decidirBash } from '../lib/guardas.mjs';

try {
  const entrada = lerEntradaHook();
  const decisao = decidirBash({
    comando: entrada.tool_input?.command ?? '',
    estrutura: carregarEstrutura(),
    ativas: tarefasAtivas(listarTarefas()),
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
  process.stderr.write(`[harness] guarda de bash falhou (bloqueando por segurança): ${e?.stack ?? e}\n`);
  process.exit(2);
}
