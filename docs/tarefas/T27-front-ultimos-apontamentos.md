# T27 — frontend: últimos apontamentos na aba Timer

- **Status:** concluida
- **Depende de:** T24, T26
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Mostrar abaixo do cartão do timer a seção "Últimos apontamentos" do mockup: os 3 últimos timers finalizados, com card, quando terminou e duração, e o link "Ver resumo" que leva à aba Resumo.

## Contexto

- `getRecentTimers` e o tipo `RecentTimer` vêm da T24 (`docs/arquitetura.md` §8). Tokens e regras de acessibilidade da T25.
- Componente com dados próprios, no mesmo padrão do `SummaryView`: chama a `api` direto e recarrega com `onTimerChanged`.

## Especificação

**`lib/format.ts`**: `formatFinishedAt(at: number, now: Date): string`, com `at` em segundos Unix e datas no fuso local:
- mesmo dia de `now`: `Hoje, 14:32`;
- dia anterior (calendário, não "24 h atrás"): `Ontem, 09:05`;
- outros dias do mesmo ano: `17 de dez., 16:00` (`Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: 'short' })`);
- outro ano: `17 de dez. de 2025, 16:00` (acrescenta `year: 'numeric'`);
- hora sempre `HH:MM` com `Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' })`.

**`components/RecentTimers.tsx`**

```ts
interface RecentTimersProps {
  onSeeAll(): void
}
```

- Ao montar, chama `getRecentTimers(3)` e se inscreve em `onTimerChanged` para recarregar, cancelando ao desmontar. Só a resposta da busca mais recente é mostrada (como no `SummaryView`).
- Cabeçalho da seção: `<h2>` "Últimos apontamentos" (18px, `letter-spacing: -0.5px`, `margin: 24px 0 12px`) e, à direita, o botão `.link` **"Ver resumo"** com `ArrowRightIcon` (`aria-hidden`), que chama `onSeeAll`.
- Lista (`<ul>`, sem tabela) no padrão do mockup: contorno `#dce5e4`, raio 14, linhas com `padding: 13px 12px` e divisória. Cada linha tem a caixa de ícone 34×34 com `CardIcon`, o código do card (peso 650), abaixo `formatFinishedAt(finishedAt, new Date())` (12px, texto secundário) e, à direita, `formatHuman(seconds)` (peso 650, `tabular-nums`).
- Estado vazio, dentro da caixa da lista, centralizado e em texto secundário: "Nenhum apontamento finalizado ainda."
- Erro em `role="alert"` (padrão "erro" da T25) no lugar da lista.

**`App.tsx`**: na aba Timer, `RecentTimers` logo abaixo do `TimerPanel`, com `onSeeAll` selecionando a aba Resumo.

**`App.test.tsx`**: o mock de `./api/timer` ganha `getRecentTimers`, que resolve `[]` no `beforeEach`.

## Arquivos permitidos

- `frontend/src/components/RecentTimers.tsx`
- `frontend/src/components/RecentTimers.test.tsx`
- `frontend/src/components/Icons.tsx`
- `frontend/src/lib/format.ts`
- `frontend/src/lib/format.test.ts`
- `frontend/src/App.tsx`
- `frontend/src/App.test.tsx`
- `frontend/src/styles.css`

## Testes obrigatórios

- [ts] `frontend/src/lib/format.test.ts` `formatFinishedAt usa Hoje e Ontem nas datas próximas` — mesmo dia → `Hoje, HH:MM`; véspera, inclusive logo após a meia-noite → `Ontem, HH:MM`
- [ts] `frontend/src/lib/format.test.ts` `formatFinishedAt mostra dia e mês nas datas antigas` — mesmo ano sem o ano; outro ano com o ano
- [ts] `frontend/src/components/RecentTimers.test.tsx` `carrega os três últimos apontamentos ao abrir` — `getRecentTimers` chamado com `3`
- [ts] `frontend/src/components/RecentTimers.test.tsx` `mostra card, data e duração de cada apontamento` — 2 itens na ordem recebida, com `formatFinishedAt` e `formatHuman`
- [ts] `frontend/src/components/RecentTimers.test.tsx` `mostra estado vazio` — "Nenhum apontamento finalizado ainda."
- [ts] `frontend/src/components/RecentTimers.test.tsx` `recarrega quando o timer muda` — o callback de `onTimerChanged` dispara nova busca
- [ts] `frontend/src/components/RecentTimers.test.tsx` `exibe o erro em um alerta` — rejeição → `getByRole('alert')` com a mensagem
- [ts] `frontend/src/components/RecentTimers.test.tsx` `cancela a inscrição ao desmontar` — unsubscribe chamado
- [ts] `frontend/src/components/RecentTimers.test.tsx` `Ver resumo chama onSeeAll` — clique no botão "Ver resumo"
- [ts] `frontend/src/App.test.tsx` `Ver resumo abre a aba Resumo` — a aba Resumo fica `aria-selected="true"` e o seletor "Período" aparece

## Critérios de aceite

- [ ] Os testes de horário não dependem do fuso da máquina: monte as datas com `new Date(ano, mês, dia, h, m)` local e, se precisar, calcule o esperado com o mesmo `Intl.DateTimeFormat`.
- [ ] Todos os testes atuais continuam passando sem mudar nome nem intenção. Em `App.test.tsx`, só o mock e o `beforeEach` ganham `getRecentTimers`.
- [ ] A lista não usa `role="status"` nem tabela, para não colidir com as consultas dos testes do `IdleBanner` e do `SummaryView`.

## Fora de escopo

- Clicar num apontamento para iniciar o card de novo, editar ou excluir apontamentos.
- Atualização periódica: a lista muda com `timer:changed`, que todo finalizar dispara.

## Registro
- 2026-12-19 11:55 — iniciada (fase vermelho)
- 2026-12-19 11:56 — vermelho confirmado: 10 teste(s) obrigatório(s) falhando
- 2026-12-19 11:57 — concluída; verificação completa ok
