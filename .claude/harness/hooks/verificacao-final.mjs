#!/usr/bin/env node
// Stop: com tarefa na fase VERDE, não deixa o Claude encerrar o turno com a verificação rápida quebrada.
// Na fase VERMELHO os testes falham de propósito, então o hook não roda.
// stop_hook_active evita laço: depois de um bloqueio, a próxima parada é liberada.
import { lerEntradaHook, CLI_VERIFICAR } from '../lib/projeto.mjs';
import { listarTarefas, tarefasAtivas } from '../lib/tarefas.mjs';
import { rodarVerificacao, formatarVerificacao } from '../lib/verificacoes.mjs';

try {
  const entrada = lerEntradaHook();
  if (entrada.stop_hook_active) process.exit(0);
  const ativas = tarefasAtivas(listarTarefas());
  if (ativas.length !== 1 || ativas[0].status !== 'verde') process.exit(0);

  const { ok, resultados } = rodarVerificacao({ rapido: true });
  if (ok) process.exit(0);
  const falhas = resultados.filter((r) => r.status === 'falha');
  process.stdout.write(
    JSON.stringify({
      decision: 'block',
      reason:
        `[harness] ${ativas[0].id} está na fase verde e a verificação rápida falhou. ` +
        `Corrija antes de encerrar (ou explique ao usuário por que não dá):\n` +
        formatarVerificacao(falhas) +
        `\n(rode \`${CLI_VERIFICAR} --rapido\` para repetir)`,
    }),
  );
  process.exit(0);
} catch (e) {
  // Não prende o usuário por erro interno do hook: só avisa.
  process.stderr.write(`[harness] verificação final com erro interno: ${e?.stack ?? e}\n`);
  process.exit(0);
}
