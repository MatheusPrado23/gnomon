#!/usr/bin/env node
// Verificação do projeto. Uso: node .claude/harness/verificar.mjs [--rapido]
//   --rapido  pula cobertura e build Windows (é o modo do hook de Stop)
import { rodarVerificacao, formatarVerificacao } from './lib/verificacoes.mjs';

const rapido = process.argv.includes('--rapido');
console.log(`Verificação ${rapido ? 'rápida' : 'completa'}\n`);
const { ok, resultados } = rodarVerificacao({
  rapido,
  aoProgredir: (r) => console.log(formatarVerificacao([r])),
});
console.log(ok ? '\nVerificação OK.' : '\nVerificação FALHOU.');
process.exit(ok ? 0 : 1);
