import { test } from 'node:test';
import assert from 'node:assert/strict';
import { decidirEdicao, decidirBash, conteudoAposEdicao, ehArquivoDeTarefa } from '../lib/guardas.mjs';
import { carregarEstrutura } from '../lib/projeto.mjs';

const estrutura = carregarEstrutura();
const tarefa = (extra = {}) => ({
  id: 'T04',
  status: 'verde',
  tdd: true,
  shellLiberado: false,
  arquivos: ['internal/domain/timer.go', 'internal/domain/timer_test.go'],
  ...extra,
});
const edicao = (rel, ativas = [tarefa()]) => decidirEdicao({ rel, estrutura, ativas });
const bash = (comando, ativas = [tarefa()]) => decidirBash({ comando, estrutura, ativas });

// ------------------------------------------------------------ edição

test('edição fora do projeto é livre (memória, scratchpad)', () => {
  assert.ok(edicao(null).permitido);
});

test('arquivos protegidos são sempre negados', () => {
  for (const rel of ['.claude/settings.json', '.claude/harness/estrutura.json', 'frontend/bindings/a/b.ts', 'go.sum', 'frontend/package-lock.json']) {
    assert.equal(edicao(rel, [tarefa({ arquivos: ['**'] })]).permitido, false, rel);
    assert.equal(edicao(rel, []).permitido, false, rel);
  }
});

// ------------------------------------------------------------ documentos (só com ordem do usuário: CLAUDE.md §3.1)

test('documentos são editáveis sem tarefa ativa e fora da lista da tarefa', () => {
  for (const rel of ['CLAUDE.md', 'README.md', 'docs/arquitetura.md', 'docs/estrutura.md', 'docs/adr/0010-x.md', 'docs/tarefas/README.md']) {
    assert.ok(edicao(rel, []).permitido, `${rel} sem tarefa ativa`);
    assert.ok(edicao(rel).permitido, `${rel} fora da lista da tarefa`);
    assert.ok(edicao(rel, [tarefa({ status: 'vermelho' })]).permitido, `${rel} na fase vermelho`);
  }
});

test('só Tnn-*.md direto em docs/tarefas é arquivo de tarefa', () => {
  assert.ok(ehArquivoDeTarefa('docs/tarefas/T22-exemplo.md'));
  for (const rel of ['docs/tarefas/README.md', 'docs/tarefas/sub/T22-x.md', 'docs/T22-x.md', 'docs/tarefas/T22-x.txt', null]) {
    assert.equal(ehArquivoDeTarefa(rel), false, String(rel));
  }
});

const REL_TAREFA = 'docs/tarefas/T22-exemplo.md';
const textoTarefa = ({ status = 'pendente', registro = [] } = {}) =>
  [
    '# T22 — Exemplo',
    '',
    `- **Status:** ${status}`,
    '- **Depende de:** T21',
    '- **TDD:** sim',
    '- **Validação manual:** não',
    '- **Shell de arquivos:** bloqueado',
    '',
    '## Objetivo', 'Fazer algo.',
    '## Arquivos permitidos', '- `internal/domain/a.go`', '- `internal/domain/a_test.go`',
    '## Testes obrigatórios', '- [go] `internal/domain` `TestA_B` — faz algo',
    '## Critérios de aceite', '- [ ] x',
    '## Fora de escopo', '- y',
    '## Registro', ...registro.map((l) => `- ${l}`),
    '',
  ].join('\n');
const editarTarefa = (antes, depois, { rel = REL_TAREFA, ativas = [] } = {}) =>
  decidirEdicao({ rel, estrutura, ativas, antes, depois });

test('tarefa nova nasce pendente, com Registro vazio e no formato', () => {
  assert.ok(editarTarefa(null, textoTarefa()).permitido);

  let r = editarTarefa(null, textoTarefa({ status: 'vermelho' }));
  assert.equal(r.permitido, false);
  assert.match(r.motivo, /pendente/);

  r = editarTarefa(null, textoTarefa({ registro: ['2026-12-19 10:00 — iniciada (fase vermelho)'] }));
  assert.equal(r.permitido, false);
  assert.match(r.motivo, /Registro/);

  r = editarTarefa(null, textoTarefa().replace('## Fora de escopo', '## Outra coisa'));
  assert.equal(r.permitido, false);
  assert.match(r.motivo, /fora do formato/);

  r = editarTarefa(null, textoTarefa(), { rel: 'docs/tarefas/T22-Exemplo.md' });
  assert.equal(r.permitido, false);
  assert.match(r.motivo, /padrão Tnn-slug/);
});

test('tarefa existente: conteúdo muda, Status e Registro não', () => {
  const registro = ['2026-12-19 10:00 — iniciada (fase vermelho)', '2026-12-19 10:30 — vermelho confirmado'];
  const antes = textoTarefa({ status: 'verde', registro });
  const ativas = [tarefa({ id: 'T22' })];

  assert.ok(editarTarefa(antes, antes.replace('Fazer algo.', 'Fazer outra coisa.'), { ativas }).permitido);
  assert.ok(
    editarTarefa(antes, antes.replace('- `internal/domain/a.go`', '- `internal/domain/a.go`\n- `internal/domain/b.go`'), { ativas }).permitido,
    'ajustar arquivos permitidos da tarefa ativa',
  );

  let r = editarTarefa(antes, antes.replace('- **Status:** verde', '- **Status:** concluida'), { ativas });
  assert.equal(r.permitido, false);
  assert.match(r.motivo, /status/);

  r = editarTarefa(antes, antes.replace(`- ${registro[1]}\n`, ''), { ativas });
  assert.equal(r.permitido, false);
  assert.match(r.motivo, /Registro/);

  r = editarTarefa(antes, `${antes}- 2026-12-19 11:00 — concluída\n`, { ativas });
  assert.equal(r.permitido, false);
  assert.match(r.motivo, /Registro/);

  r = editarTarefa(antes, `${antes}\n## Notas\n- z\n`, { ativas });
  assert.equal(r.permitido, false);
  assert.match(r.motivo, /última seção/);
});

test('edição de tarefa que a ferramenta vai recusar passa adiante', () => {
  assert.ok(editarTarefa(textoTarefa(), null).permitido);
});

test('conteudoAposEdicao simula Write, Edit e MultiEdit', () => {
  assert.equal(conteudoAposEdicao('a', 'Write', { content: 'b' }), 'b');
  assert.equal(conteudoAposEdicao(null, 'Write', { content: 'novo' }), 'novo');

  assert.equal(conteudoAposEdicao('um dois', 'Edit', { old_string: 'dois', new_string: 'três' }), 'um três');
  assert.equal(conteudoAposEdicao('um dois', 'Edit', { old_string: 'dois', new_string: '$& $1' }), 'um $& $1', 'sem padrões de String.replace');
  assert.equal(conteudoAposEdicao('um dois', 'Edit', { old_string: 'cinco', new_string: 'x' }), null, 'não encontrado');
  assert.equal(conteudoAposEdicao('a a', 'Edit', { old_string: 'a', new_string: 'b' }), null, 'ambíguo');
  assert.equal(conteudoAposEdicao('a a', 'Edit', { old_string: 'a', new_string: 'b', replace_all: true }), 'b b');
  assert.equal(conteudoAposEdicao(null, 'Edit', { old_string: '', new_string: 'criado' }), 'criado');
  assert.equal(conteudoAposEdicao(null, 'Edit', { old_string: 'a', new_string: 'b' }), null, 'arquivo inexistente');

  const edits = [
    { old_string: 'um', new_string: 'dois' },
    { old_string: 'dois dois', new_string: 'três' },
  ];
  assert.equal(conteudoAposEdicao('um dois', 'MultiEdit', { edits }), 'três');
  assert.equal(conteudoAposEdicao('um', 'MultiEdit', { edits }), null, 'segunda edição não encontra o texto');

  assert.equal(conteudoAposEdicao('a', 'NotebookEdit', {}), null);
});

test('arquivo fora da estrutura é negado mesmo se a tarefa listar', () => {
  const r = edicao('internal/utils/helpers.go', [tarefa({ arquivos: ['internal/utils/helpers.go'] })]);
  assert.equal(r.permitido, false);
  assert.match(r.motivo, /estrutura travada/);
});

test('diretórios gerados são negados', () => {
  assert.equal(edicao('frontend/node_modules/react/index.js').permitido, false);
  assert.equal(edicao('frontend/dist/index.html').permitido, false);
});

test('sem tarefa ativa nada é editável', () => {
  const r = edicao('internal/domain/timer.go', []);
  assert.equal(r.permitido, false);
  assert.match(r.motivo, /Nenhuma tarefa ativa/);
});

test('arquivo da estrutura mas fora da tarefa é negado', () => {
  const r = edicao('internal/domain/card.go');
  assert.equal(r.permitido, false);
  assert.match(r.motivo, /Arquivos permitidos/);
});

test('fase vermelho libera só arquivos de teste', () => {
  const ativa = [tarefa({ status: 'vermelho' })];
  assert.ok(edicao('internal/domain/timer_test.go', ativa).permitido);
  const r = edicao('internal/domain/timer.go', ativa);
  assert.equal(r.permitido, false);
  assert.match(r.motivo, /VERMELHO/);
});

test('fase vermelho de tarefa sem TDD não restringe', () => {
  assert.ok(edicao('internal/domain/timer.go', [tarefa({ status: 'vermelho', tdd: false })]).permitido);
});

test('fase verde libera todos os arquivos da tarefa', () => {
  assert.ok(edicao('internal/domain/timer.go').permitido);
});

test('duas tarefas ativas bloqueiam tudo', () => {
  assert.equal(edicao('internal/domain/timer.go', [tarefa(), tarefa({ id: 'T05' })]).permitido, false);
});

// ------------------------------------------------------------ bash

test('comandos de teste e leitura passam', () => {
  for (const c of [
    'go test ./internal/... 2>&1 | tail -50',
    'go test -run TestTimer -v ./internal/domain',
    'cd frontend && npm test',
    'npm --prefix frontend run typecheck',
    'git status && git diff',
    'node .claude/harness/tarefa.mjs concluir',
    'go build ./... > /dev/null',
    'go test ./... > /tmp/saida.txt',
    'echo "a > b"',
    'npx vitest run src/lib/format.test.ts',
    'go mod tidy',
    'npm install',
  ]) {
    assert.ok(bash(c).permitido, c);
  }
});

test('comandos de arquivo são negados sem shell liberado', () => {
  for (const c of ['rm -rf internal', 'mkdir internal/utils', 'touch a.go', 'mv a.go b.go', 'cp a b', 'sed -i s/a/b/ x.go', 'cat <<EOF > x.go', 'echo x >> main.go', 'find . -name "*.go" -delete', 'sudo rm x', 'FOO=1 rm x', 'ls | xargs rm']) {
    assert.equal(bash(c).permitido, false, c);
  }
});

test('shell liberado permite comandos de arquivo', () => {
  const ativa = [tarefa({ shellLiberado: true })];
  for (const c of ['mkdir -p frontend/src/test', 'cp -r /tmp/app/* .', 'rm greetservice.go']) {
    assert.ok(bash(c, ativa).permitido, c);
  }
});

test('script inline escrevendo arquivo é negado', () => {
  assert.equal(bash(`node -e "require('fs').writeFileSync('x.go','')"`).permitido, false);
  assert.ok(bash(`node -e "console.log(1+1)"`).permitido);
});

test('flags e comandos exclusivos do usuário são negados mesmo com shell liberado', () => {
  const ativa = [tarefa({ shellLiberado: true })];
  assert.equal(bash('node .claude/harness/tarefa.mjs concluir --aprovado-por-humano', ativa).permitido, false);
  assert.equal(bash('node .claude/harness/tarefa.mjs reabrir T03', ativa).permitido, false);
});

test('git destrutivo é negado', () => {
  for (const c of ['git push origin main', 'git reset --hard HEAD', 'git clean -fd', 'git checkout -- .', 'git stash']) {
    assert.equal(bash(c, [tarefa({ shellLiberado: true })]).permitido, false, c);
  }
});

test('dependências fora da lista são negadas', () => {
  assert.equal(bash('go get github.com/stretchr/testify').permitido, false);
  assert.equal(bash('npm install lodash').permitido, false);
  assert.equal(bash('npm --prefix frontend i -D jest').permitido, false);
  assert.equal(bash('yarn add react').permitido, false);
  assert.equal(bash('npx create-react-app x').permitido, false);
  assert.equal(bash('go install github.com/wailsapp/wails/v3/cmd/wails3@latest').permitido, false);
});

test('dependências da lista são permitidas', () => {
  assert.ok(bash('go get modernc.org/sqlite@latest').permitido);
  assert.ok(bash('go get github.com/wailsapp/wails/v3@v3.1.0').permitido);
  assert.ok(bash('go get golang.org/x/sys/windows').permitido);
  assert.ok(bash('npm --prefix frontend install -D vitest jsdom @testing-library/react @testing-library/jest-dom@6').permitido);
});
