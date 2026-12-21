// Valida as tarefas REAIS de docs/tarefas contra o formato e a estrutura travada.
// Roda em toda verificação: se o usuário editar uma tarefa e quebrar o formato, a verificação falha.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { listarTarefas, parseTarefa, tarefasAtivas, porId } from '../lib/tarefas.mjs';
import { carregarEstrutura, ehArquivoDeTeste } from '../lib/projeto.mjs';
import { casaAlgum, casaGlob } from '../lib/glob.mjs';
import { dependenciasDiretasGo } from '../lib/verificacoes.mjs';

const tarefas = listarTarefas();
const estrutura = carregarEstrutura();

test('existem tarefas e todas seguem o formato', () => {
  assert.ok(tarefas.length > 0, 'nenhuma tarefa em docs/tarefas');
  for (const t of tarefas) assert.deepEqual(t.erros, [], `${t.id}: ${t.erros.join('; ')}`);
});

test('ids são únicos e sequenciais', () => {
  const ids = tarefas.map((t) => t.id);
  assert.equal(new Set(ids).size, ids.length);
  ids.forEach((id, i) => assert.equal(id, `T${String(i + 1).padStart(2, '0')}`));
});

test('dependências existem, apontam para trás e não formam ciclo', () => {
  for (const t of tarefas) {
    for (const d of t.depende) {
      assert.ok(porId(tarefas, d), `${t.id} depende de ${d}, que não existe`);
      assert.ok(d < t.id, `${t.id} depende de ${d}, que vem depois`);
    }
  }
});

test('no máximo uma tarefa ativa e concluídas só dependem de concluídas', () => {
  assert.ok(tarefasAtivas(tarefas).length <= 1);
  for (const t of tarefas.filter((x) => ['concluida', 'vermelho', 'verde'].includes(x.status))) {
    for (const d of t.depende) assert.equal(porId(tarefas, d).status, 'concluida', `${t.id} avançou sem ${d} concluída`);
  }
});

test('arquivos permitidos respeitam a estrutura e não tocam protegidos', () => {
  for (const t of tarefas) {
    for (const a of t.arquivos) {
      const exemplo = a.replace(/\*\*/g, 'x/y').replace(/\*/g, 'x').replace(/\{([^,}]+)[^}]*\}/g, '$1');
      assert.ok(casaAlgum(exemplo, estrutura.permitidos), `${t.id}: "${a}" fora da estrutura`);
      assert.ok(!casaAlgum(exemplo, estrutura.protegidos), `${t.id}: "${a}" é protegido`);
    }
  }
});

test('testes obrigatórios apontam para arquivos de teste permitidos na própria tarefa', () => {
  for (const t of tarefas) {
    for (const x of t.testes) {
      if (x.tipo === 'go') {
        assert.match(x.nome, /^Test[A-Z0-9_]\w*$/, `${t.id}: nome Go inválido ${x.nome}`);
        assert.ok(
          t.arquivos.some((a) => a.startsWith(`${x.alvo}/`) && ehArquivoDeTeste(a)),
          `${t.id}: nenhum *_test.go de ${x.alvo} em Arquivos permitidos`,
        );
      } else {
        assert.ok(ehArquivoDeTeste(x.alvo), `${t.id}: ${x.alvo} não é arquivo de teste`);
        assert.ok(t.arquivos.some((a) => casaGlob(x.alvo, a)), `${t.id}: ${x.alvo} não está em Arquivos permitidos`);
      }
    }
    const nomes = t.testes.map((x) => `${x.alvo}|${x.nome}`);
    assert.equal(new Set(nomes).size, nomes.length, `${t.id}: teste obrigatório duplicado`);
  }
});

test('"## Registro" é a última seção (o CLI acrescenta linhas no fim)', () => {
  for (const t of tarefas) {
    const secoes = Object.keys(t.secoes);
    assert.equal(secoes.at(-1), 'registro', `${t.id}: última seção é "${secoes.at(-1)}"`);
  }
});

test('parser aceita o formato documentado', () => {
  const t = parseTarefa(
    [
      '# T09 — Exemplo',
      '',
      '- **Status:** pendente',
      '- **Depende de:** T01, T02',
      '- **TDD:** sim',
      '- **Validação manual:** não',
      '- **Shell de arquivos:** bloqueado',
      '',
      '## Objetivo', 'x',
      '## Arquivos permitidos', '- `internal/domain/a.go`', '- `internal/domain/a_test.go`',
      '## Testes obrigatórios', '- [go] `internal/domain` `TestA_B` — faz algo',
      '## Critérios de aceite', '- [ ] x',
      '## Fora de escopo', '- y',
      '## Registro',
    ].join('\n'),
    '/x/T09-exemplo.md',
  );
  assert.deepEqual(t.erros, []);
  assert.equal(t.id, 'T09');
  assert.deepEqual(t.depende, ['T01', 'T02']);
  assert.equal(t.testes[0].nome, 'TestA_B');
  assert.equal(t.tdd, true);
  assert.equal(t.validacaoManual, false);
});

test('go.mod: só requires diretos contam', () => {
  const mod = [
    'module apontador',
    'require modernc.org/sqlite v1.0.0',
    'require (',
    '\tgithub.com/wailsapp/wails/v3 v3.1.0',
    '\tgithub.com/x/y v1.0.0 // indirect',
    ')',
  ].join('\n');
  assert.deepEqual(dependenciasDiretasGo(mod), ['modernc.org/sqlite', 'github.com/wailsapp/wails/v3']);
});
