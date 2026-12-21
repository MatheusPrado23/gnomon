# T26 — frontend: TimerPanel no layout novo

- **Status:** concluida
- **Depende de:** T25
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Redesenhar a aba Timer com o formulário e o cartão escuro do mockup: estado em pílula, tempo grande, mostrador e ações com ícone. Todos os comportamentos atuais ficam: troca com confirmação (RN-03), retomar o mesmo card (RN-04), motivos de pausa (RN-08, RN-10, RN-11), total ao finalizar e erros.

## Contexto

- Tokens e convenções da T25 (cores, raios, `.primary`, `.link`, regra dos ícones e do `role="status"`).
- `docs/arquitetura.md` §5 e §9. As props de `TimerPanel` não mudam.

## Especificação

**Formulário** (no topo, fora do cartão)
- Rótulo **"Card do Jira"** (peso 650), campo com placeholder `Ex. PROJ-123` (raio 10, `padding: 12px 13px`, contorno `#cbdad8`, fundo `#fbfdfc`) e botão **"Iniciar"** (`.primary`) na mesma linha.
- O botão segue as regras atuais: desabilitado com código inválido ou `busy`; **continua habilitado com timer ativo**, porque iniciar outro card pede confirmação (RN-03) e o mesmo card pausado é retomado (RN-04).
- Dica abaixo do campo (12px, texto secundário, `aria-live="polite"`, sem `role`):
  - sem timer ativo (nulo ou finalizado): "Informe o card para iniciar uma atividade.";
  - com timer ativo: `Iniciar outro card finaliza ${cardKey}.`
- A confirmação de troca substitui a dica enquanto está aberta: caixa no padrão realce claro (fundo `#e7f3ef`, borda `#c9e4dd`, raio 14) com o texto atual "Iniciar PROJ-2 vai finalizar PROJ-1.", **Confirmar** (`.primary`) e **Cancelar** (`.link`).
- O erro fica logo abaixo do formulário, em `role="alert"`, no padrão "erro" da T25 (raio 10, `padding: 10px 12px`).

**Cartão do timer** (sempre visível)
- Fundo `linear-gradient(125deg, #123f40, #14645e)`, texto branco, raio 18, `padding: 20px` (16px em ≤ 420px).
- Linha de cima: à esquerda o card do timer, ativo ou recém-finalizado (15px, peso 700), ou "Nenhum card em andamento" sem timer. À direita, a pílula de estado (fundo `#ffffff1c`, borda `#ffffff25`, texto `#d6f5ed`, raio 20, ponto de 8px):

  | Estado | Pílula | Ponto | Legenda abaixo do tempo |
  |---|---|---|---|
  | sem timer | Pronto | `#d6f5ed` | Tempo decorrido |
  | rodando | Rodando | `#70e0b8` | Tempo decorrido |
  | pausado manualmente | Pausado | `#f5c26b` | Tempo decorrido |
  | pausado por `idle` | Pausado | `#f5c26b` | Pausado por inatividade |
  | pausado por `recovery` | Pausado | `#f5c26b` | Pausado porque o app foi encerrado inesperadamente |
  | pausado por `shutdown` | Pausado | `#f5c26b` | Pausado porque o app foi fechado |
  | finalizado | Finalizado | `#d6f5ed` | `PROJ-1 finalizado: 1h 05m` (texto atual) |

- Tempo: `formatClock(elapsed)` com `role="timer"`, `font-variant-numeric: tabular-nums`, `font-size: clamp(34px, 9vw, 54px)`, peso 600, `letter-spacing: -2px`. Sem timer mostra `00:00:00`. Legenda 12px `#b4d7d1`.
- Mostrador à direita do tempo (SVG `aria-hidden`, 64px, 48px em ≤ 420px): trilha `#ffffff28` e arco `#83e4bd` (r = 27, traço 4, começa no topo) proporcional a `elapsed % 60` sobre 60, e ponteiros `#d9f4e9`. O ícone vem de `Icons.tsx` (`DialIcon` com prop de progresso de 0 a 1).
- Ações, só com timer ativo, dividindo a largura: **Pausar**/**Retomar** (contorno `#ffffff49`, fundo `#ffffff13`, texto branco) e **Finalizar** (fundo `#d9f4e9`, texto `#164940`), com ícones `PauseIcon`, `PlayIcon` e `CheckIcon` (`aria-hidden`). Desabilitadas com `busy`.
- Os textos exatos que os testes atuais procuram continuam em elementos próprios: o código do card ("PROJ-1"), a pílula ("Rodando", "Pausado") e o tempo ("00:01:05").

## Arquivos permitidos

- `frontend/src/components/TimerPanel.tsx`
- `frontend/src/components/TimerPanel.test.tsx`
- `frontend/src/components/Icons.tsx`
- `frontend/src/styles.css`

## Testes obrigatórios

- [ts] `frontend/src/components/TimerPanel.test.tsx` `mostra Pronto e o relógio zerado sem timer` — "Nenhum card em andamento", "Pronto" e `getByRole('timer')` com `00:00:00`
- [ts] `frontend/src/components/TimerPanel.test.tsx` `mostra Finalizado e o tempo total no cartão do timer finalizado` — "Finalizado" e `getByRole('timer')` com `01:05:00` para 3900 s
- [ts] `frontend/src/components/TimerPanel.test.tsx` `mostra a dica do formulário conforme o estado` — sem timer → "Informe o card para iniciar uma atividade."; rodando → "Iniciar outro card finaliza PROJ-1."
- [ts] `frontend/src/components/TimerPanel.test.tsx` `explica o motivo da pausa na legenda do tempo` — `getByText('Pausado por inatividade')` exato; pausa manual → "Tempo decorrido"
- [ts] `frontend/src/components/TimerPanel.test.tsx` `a confirmação de troca substitui a dica` — com a confirmação aberta, a dica some; Cancelar a traz de volta

## Critérios de aceite

- [ ] Todos os testes atuais de `TimerPanel.test.tsx` e `App.test.tsx` continuam passando sem mudar nome nem intenção.
- [ ] Componente continua só de apresentação: sem chamadas à `api` e sem estado além do formulário e da confirmação.
- [ ] O cartão cabe em 420 px de largura sem rolagem horizontal.

## Fora de escopo

- Últimos apontamentos e o link "Ver resumo" (T27). Resumo (T28).
- Animação contínua do mostrador além da atualização a cada segundo que `useElapsed` já faz.

## Registro
- 2026-12-19 11:52 — iniciada (fase vermelho)
- 2026-12-19 11:53 — vermelho confirmado: 5 teste(s) obrigatório(s) falhando
- 2026-12-19 11:54 — concluída; verificação completa ok
