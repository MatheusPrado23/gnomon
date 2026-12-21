# T29 — Janela maior e rolagem só nos últimos apontamentos

- **Status:** concluida
- **Depende de:** T28
- **TDD:** sim
- **Validação manual:** sim
- **Shell de arquivos:** bloqueado

## Objetivo

Abrir a janela num tamanho em que a aba Timer cabe inteira, sem barra de rolagem, com o timer rodando e três apontamentos recentes. Quando faltar altura (janela menor, aviso de inatividade ou confirmação de troca de card na tela), só a lista de "Últimos apontamentos" rola: cabeçalho, abas, campo do card e cartão do timer ficam fixos e sempre visíveis.

## Contexto

- Hoje a janela é `420×640` (`main.go`). No Wails v3, `Width` e `Height` são o tamanho **externo** em DIP: incluem a barra de título (~31 px) e as bordas invisíveis do Windows (~8 px embaixo e nas laterais). A área útil fica perto de `404×601`.
- Medida no print da T28 (escala 100%): a aba Timer sem card e com três recentes ocupa ~730 px de altura. Rodando, os botões Pausar e Finalizar somam ~44 px, o que dá ~776 px. Por isso a janela vai para `480×840`: área útil de ~`464×800`, com folga de ~24 px no estado rodando, e proporção parecida com a de hoje.
- O layout de janela (o app ocupa a janela toda, com espaçamentos compactos) está em `@media (max-width: 420px)` (T25 e T26). Com a janela mais larga, esse limite precisa subir, senão o app vira o cartão flutuante do layout largo, com margens de 40 px.
- Em telas com área útil menor que 840 px de altura (1366×768, ou 1080p com escala de 150%), a janela abre maior que a tela. A rolagem da lista cobre o redimensionamento, mas ajustar o tamanho inicial ao monitor fica fora desta tarefa.

## Especificação

**`main.go`**: a janela principal abre com `Width: 480`, `Height: 840`, `MinWidth: 420` e `MinHeight: 640`. Os valores ficam em constantes com nome e comentário, e nada mais muda em `main.go`.

**`frontend/src/styles.css`**
- O layout de janela passa de `max-width: 420px` para `max-width: 520px`, nos dois blocos (o do app e o do cartão do timer, com o mostrador de 48 px). Dentro dele, os espaçamentos atuais não mudam.
- No layout de janela, o app ocupa a altura da janela (`height: 100vh`, no lugar de `min-height`) e é uma coluna flex:
  - cabeçalho e abas não encolhem;
  - `.content` ocupa o resto (`flex: 1`, `min-height: 0`), rola na vertical quando precisa e é uma coluna flex cujos filhos não encolhem (o aviso de inatividade e o painel do Resumo);
  - o painel da aba Timer (`.tab-panel-timer`) é a exceção: ocupa o resto do `.content` e não rola. Nele, o formulário e o cartão do timer não encolhem, e a seção de recentes ocupa o espaço que sobra;
  - a lista de recentes tem o tamanho do conteúdo quando cabe. Quando não cabe, encolhe e rola na vertical (`overflow-y: auto`), dentro da caixa de cantos arredondados, com barra fina (`scrollbar-width: thin`);
  - a lista não encolhe abaixo de uma linha (~70 px). Abaixo disso, o `.content` inteiro rola, como reserva para janelas muito baixas.
- Aba Resumo: cabeçalho e abas ficam fixos e o conteúdo rola abaixo deles. Sem rolagem horizontal em nenhuma aba.
- Fora do layout de janela (janela larga ou maximizada), nada muda: cartão centralizado e a página rola.

**`frontend/src/App.tsx`**: o `tabpanel` ganha a classe `tab-panel-timer` só na aba Timer (`tab-panel tab-panel-timer`). Na aba Resumo, continua `tab-panel`.

**`frontend/src/components/RecentTimers.tsx`**: a `<ul>` da lista é o contêiner que rola. Ela recebe `tabIndex={0}`, para rolar pelo teclado, e o nome da seção (`aria-labelledby` no `<h2>` "Últimos apontamentos"). O estado vazio e o de erro não criam essa parada de foco. Textos, ordem, limite de três e recarga não mudam.

## Arquivos permitidos

- `main.go`
- `frontend/src/App.tsx`
- `frontend/src/App.test.tsx`
- `frontend/src/components/RecentTimers.tsx`
- `frontend/src/components/RecentTimers.test.tsx`
- `frontend/src/styles.css`

## Testes obrigatórios

- [ts] `frontend/src/components/RecentTimers.test.tsx` `a lista recebe foco pelo teclado para rolar` — com apontamentos, a `list` de nome "Últimos apontamentos" é o próximo foco depois de "Ver resumo" (`user.tab()`)
- [ts] `frontend/src/App.test.tsx` `só o painel da aba Timer usa o layout de lista rolável` — o `tabpanel` tem a classe `tab-panel-timer` na aba Timer e não a tem depois de abrir o Resumo

## Critérios de aceite

Automáticos:
- [ ] Os testes atuais de `RecentTimers.test.tsx` e `App.test.tsx` continuam passando sem mudar nome nem intenção.
- [ ] Teste extra recomendado: `o estado vazio não cria parada de foco na lista`.
- [ ] `node .claude/harness/tarefa.mjs concluir` passa a verificação completa (cobertura e build Windows).

Manuais (o usuário, no Windows):
- [ ] A janela abre com ~480×840 e não fica menor que 420×640 ao redimensionar.
- [ ] Aba Timer com três apontamentos recentes, sem barra de rolagem: sem card, rodando (com Pausar e Finalizar) e pausado.
- [ ] Ao diminuir a altura da janela, só a lista de "Últimos apontamentos" rola, dentro da caixa dela. Cabeçalho, abas, campo do card e cartão do timer ficam parados e visíveis.
- [ ] Com o aviso de inatividade ou a confirmação de troca de card na tela, o cartão do timer continua visível e a lista rola se faltar espaço.
- [ ] Tab chega à lista depois de "Ver resumo", com o anel de foco, e as setas rolam a lista.
- [ ] Aba Resumo: cabeçalho e abas fixos, conteúdo rolando abaixo deles, sem rolagem horizontal.
- [ ] Janela maximizada: o cartão centralizado de antes, sem regressão.
- [ ] O visual aprovado na T28 não muda, fora o tamanho da janela e a rolagem.

O usuário confirma com `node .claude/harness/tarefa.mjs concluir --aprovado-por-humano`.

## Fora de escopo

- Cores, fontes, espaçamentos e textos das telas (aprovados na T28).
- Ajustar o tamanho inicial ao monitor, ou lembrar o tamanho e a posição da janela entre execuções.
- Mostrar mais de três apontamentos recentes.
- Documentos: `docs/arquitetura.md` ainda cita a janela 420×640. Só muda com ordem do usuário.

## Registro
- 2026-12-19 12:43 — iniciada (fase vermelho)
- 2026-12-19 12:44 — vermelho confirmado: 2 teste(s) obrigatório(s) falhando
- 2026-12-19 12:49 — verificação automática ok; aguardando validação manual do usuário
- 2026-12-19 12:55 — concluída (validação manual aprovada pelo usuário); verificação completa ok
