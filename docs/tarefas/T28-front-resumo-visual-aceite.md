# T28 — frontend: Resumo no layout novo, apontamentos por dia e aceite visual

- **Status:** concluida
- **Depende de:** T27
- **TDD:** sim
- **Validação manual:** sim
- **Shell de arquivos:** bloqueado

## Objetivo

Redesenhar a aba Resumo com o filtro, a caixa de total e as listas do mockup. Ela ganha a seção "Apontamentos por dia" e mantém tudo o que existe hoje: os 5 períodos, o personalizado com De/Até/Aplicar, Atualizar, o tempo por card com total e os estados vazio e de erro. Fecha a série com o aceite visual no Windows.

## Contexto

- `getDailySummary` e o tipo `DailySummaryView` vêm da T24 (`docs/arquitetura.md` §8). Tokens e regras de acessibilidade da T25; `CardIcon` e o padrão de lista da T27.
- O tempo por card do período continua sendo a visão principal (é o que vai para o worklog do Jira). A visão por dia vem abaixo dela.

## Especificação

**`lib/format.ts`**: `formatDayLabel(date: string, now: Date): string`, com `date` em `YYYY-MM-DD` interpretado como dia local (`new Date(ano, mês - 1, dia)`, nunca `new Date('YYYY-MM-DD')`, que é UTC):
- o dia de `now`: `Hoje`; o dia anterior: `Ontem`;
- outros: `Intl.DateTimeFormat('pt-BR', { weekday: 'short', day: '2-digit', month: 'short', year: 'numeric' })`, ex.: `sex., 18 de dez. de 2026`.

**`components/SummaryView.tsx`**
- Filtro numa linha (`margin-bottom: 16px`): rótulo **"Período"**, o seletor com as opções atuais (**Hoje**, **Semana**, **Mês**, **Tudo**, **Personalizado**, mesmos valores, Hoje por padrão; contorno `#dce5e4`, raio 9, `padding: 9px`) e o botão `.link` **"Atualizar"** com `RefreshIcon` (`aria-hidden`).
- Personalizado: linha com os campos `type="date"` **"De"** e **"Até"** no estilo dos campos da T26 e **"Aplicar"** (`.primary`), com as regras atuais.
- Caixa de total, sempre que houver resumo: fundo `#e7f3ef`, borda `#c9e4dd`, raio 15, `padding: 18px`, `margin-bottom: 20px`. Dentro dela: o sobretítulo "Tempo total no período" (11px, maiúsculas, `letter-spacing: 1.5px`, peso 700, texto secundário), o total em `formatHuman` (34px, `letter-spacing: -1.5px`, cor `#135a50`) e a contagem "1 card" ou "N cards" (12px, texto secundário). Com 0 cards, mostra "0m" e "0 cards".
- Seção "Tempo por card" (`<h2>`): a **tabela atual**, estilizada como a lista do mockup (contorno `#dce5e4`, raio 14, linhas com `padding: 13px 12px`, `CardIcon` em caixa de 34×34 antes do código e duração à direita em `tabular-nums`). O `<thead>` fica visualmente oculto, mas acessível (cabeçalhos **Card** e **Tempo**). O `<tfoot>` **Total** continua visível, em peso 650 e com fundo `#e7f3ef`. Nenhum texto extra nas linhas: os testes comparam o `textContent` delas.
- Estado vazio: "Nenhum tempo registrado no período.", centralizado e em texto secundário, dentro de uma caixa no padrão da lista, sem tabela.
- Seção "Apontamentos por dia" (`<h2>`), só quando o período não é **Hoje** (que teria um dia só, igual à tabela) e houver dias. Cada dia é uma `<section>` com `<h3>` `formatDayLabel(date, new Date())` (16px), a pílula do total do dia à direita (13px, peso 650, texto `#126d63`, fundo `#e7f3ef`, raio 20, `padding: 5px 9px`) e uma lista `<ul>` com uma linha por card (ícone, código e duração), na ordem recebida. Sem tabela.
- Dados: no mesmo efeito de hoje (abrir, trocar o período, Aplicar, Atualizar e `timer:changed`), busca `getSummary(request)` e, se o período não for `today`, também `getDailySummary(request)`. Só as respostas da busca mais recente valem. Um erro em qualquer das duas aparece em **um** `role="alert"`, e uma nova busca bem-sucedida o limpa.

**`App.test.tsx`**: o mock de `./api/timer` ganha `getDailySummary`, que resolve `{ from: 0, to: 0, days: [] }` no `beforeEach`.

## Arquivos permitidos

- `frontend/src/components/SummaryView.tsx`
- `frontend/src/components/SummaryView.test.tsx`
- `frontend/src/components/Icons.tsx`
- `frontend/src/lib/format.ts`
- `frontend/src/lib/format.test.ts`
- `frontend/src/App.test.tsx`
- `frontend/src/styles.css`

## Testes obrigatórios

- [ts] `frontend/src/lib/format.test.ts` `formatDayLabel usa Hoje e Ontem` — inclusive na virada do mês e do ano
- [ts] `frontend/src/lib/format.test.ts` `formatDayLabel mostra dia da semana, dia, mês e ano nas outras datas` — data antiga formatada com o `Intl` da especificação
- [ts] `frontend/src/components/SummaryView.test.tsx` `destaca o total do período e a quantidade de cards` — "Tempo total no período" e "2 cards" com os dois cards do resumo
- [ts] `frontend/src/components/SummaryView.test.tsx` `busca os apontamentos por dia do mesmo período` — Semana, Atualizar e `timer:changed` chamam `getDailySummary` com o mesmo pedido do `getSummary`
- [ts] `frontend/src/components/SummaryView.test.tsx` `mostra os apontamentos agrupados por dia` — 2 dias: título de cada dia, total do dia e cards na ordem recebida (consulta dentro da `section` de cada dia)
- [ts] `frontend/src/components/SummaryView.test.tsx` `exibe o erro do resumo por dia em um alerta` — Semana com `getDailySummary` rejeitando → um único `alert` com a mensagem

## Critérios de aceite

Automáticos:
- [ ] Todos os testes atuais de `SummaryView.test.tsx` e `App.test.tsx` continuam passando sem mudar nome nem intenção, inclusive `oferece os períodos Hoje, Semana, Mês, Tudo e Personalizado`, `mostra total e linhas por card` e `ignora a resposta atrasada de um período anterior`. No arquivo, só o mock e o `beforeEach` ganham `getDailySummary`.
- [ ] Teste extra recomendado: `no período Hoje não busca os apontamentos por dia`.
- [ ] `node .claude/harness/tarefa.mjs concluir` passa a verificação completa (cobertura e build Windows).

Manuais (o usuário, no Windows, com o executável de `wails3 build`, comparando com `docs/.tmp/apontador.html` enquanto existir):
- [ ] Janela 420×640: cabeçalho com logo, "Apontador" e "Controle de tempo", e abas segmentadas, como no mockup. O conteúdo rola na vertical e não há rolagem horizontal.
- [ ] Timer sem card: cartão escuro com "Nenhum card em andamento", "Pronto" e 00:00:00, sem ações.
- [ ] Rodando: pílula "Rodando", tempo e mostrador andando a cada segundo, Pausar e Finalizar com ícones. Pausar mostra "Pausado" e Retomar.
- [ ] RN-03: com PROJ-1 ativo, iniciar PROJ-2 mostra a confirmação no lugar da dica; Cancelar e Confirmar funcionam.
- [ ] RN-04: iniciar de novo o card pausado retoma o mesmo timer, sem confirmação.
- [ ] RN-08: depois de 5+ min parado, o aviso amarelo aparece nas duas abas, com Retomar e Dispensar, e a legenda do cartão diz "Pausado por inatividade".
- [ ] Finalizar: cartão com "Finalizado" e "PROJ-1 finalizado: …". O timer aparece no topo de "Últimos apontamentos" com "Hoje, HH:MM" e a duração. "Ver resumo" abre o Resumo.
- [ ] Resumo: os 5 períodos, Personalizado com De/Até/Aplicar, Atualizar, a caixa de total com a contagem de cards, "Tempo por card" com o Total e, fora de Hoje, "Apontamentos por dia", com um timer que passou da meia-noite dividido entre os dois dias.
- [ ] Estados vazio e de erro no novo visual. Foco visível (anel verde-claro) ao navegar com Tab.
- [ ] A bandeja do sistema (T19) continua funcionando.

O usuário confirma com `node .claude/harness/tarefa.mjs concluir --aprovado-por-humano` e, aprovado o visual, apaga `docs/.tmp/`. O harness bloqueia `rm` para o Claude, e a pasta é só referência.

## Fora de escopo

- Gráficos, exportação, edição ou exclusão de tempos.
- Trocar os rótulos ou o significado dos períodos (RN-13): o "Últimos 7 dias" do mockup não substitui a **Semana** (segunda a segunda).
- README: atualizar a descrição das telas só com ordem do usuário.

## Registro
- 2026-12-19 11:58 — iniciada (fase vermelho)
- 2026-12-19 11:59 — vermelho confirmado: 6 teste(s) obrigatório(s) falhando
- 2026-12-19 12:02 — verificação automática ok; aguardando validação manual do usuário
- 2026-12-19 12:43 — concluída (validação manual aprovada pelo usuário); verificação completa ok
