# T16 — frontend: TimerPanel

- **Status:** concluida
- **Depende de:** T15
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Tela principal do timer: informar o card, ver o tempo correndo e iniciar, pausar, retomar ou finalizar, com confirmação antes de trocar de card (RN-03).

## Contexto

`docs/arquitetura.md` §5 (RN-01, RN-03, RN-04, RN-08, RN-10, RN-11) e §9.

## Especificação

Componente de apresentação (sem chamar a api diretamente):

```ts
interface TimerPanelProps {
  timer: ActiveTimer | null
  elapsed: number
  error: string | null
  busy: boolean
  onStart(cardKey: string): void
  onPause(): void
  onResume(): void
  onFinish(): void
}
```

- Campo com rótulo **"Card do Jira"** e botão **"Iniciar"**. O botão fica desabilitado enquanto `normalizeCardKey` retorna `null` ou `busy` é true. Enter no campo equivale a clicar. `onStart` recebe o código **normalizado**.
- Timer ativo: mostra o código do card, o tempo `formatClock(elapsed)` e o estado ("Rodando" ou "Pausado").
  - Rodando: botões **"Pausar"** e **"Finalizar"**.
  - Pausado: botões **"Retomar"** e **"Finalizar"**, com o motivo da última pausa: `idle` → "por inatividade", `recovery` → "o app foi encerrado inesperadamente", `shutdown` → "o app foi fechado".
- Iniciar outro card com timer ativo exige confirmação inline: o texto "Iniciar PROJ-2 vai finalizar PROJ-1." com botões **"Confirmar"** e **"Cancelar"**. Só "Confirmar" chama `onStart`.
- Iniciar o mesmo card do timer pausado chama `onStart` direto (o backend retoma).
- Timer finalizado (`active=false`, `status='finished'`): mostra "PROJ-1 finalizado: 1h 05m" (`formatHuman`).
- `error` aparece em um elemento com `role="alert"`.

## Arquivos permitidos

- `frontend/src/components/TimerPanel.tsx`
- `frontend/src/components/TimerPanel.test.tsx`

## Testes obrigatórios

- [ts] `frontend/src/components/TimerPanel.test.tsx` `desabilita Iniciar enquanto o código do card é inválido` — vazio e `PROJ` desabilitam; `proj-1` habilita
- [ts] `frontend/src/components/TimerPanel.test.tsx` `inicia o timer com o código normalizado` — digita `" proj-7 "` + Enter → `onStart('PROJ-7')`
- [ts] `frontend/src/components/TimerPanel.test.tsx` `mostra card, tempo e ações quando rodando` — `PROJ-1`, `00:01:05`, Pausar e Finalizar
- [ts] `frontend/src/components/TimerPanel.test.tsx` `mostra Retomar e o motivo quando pausado` — `lastEndReason: 'idle'` → "por inatividade"
- [ts] `frontend/src/components/TimerPanel.test.tsx` `pede confirmação antes de trocar de card com timer ativo` — Cancelar não chama; Confirmar chama `onStart('PROJ-2')`
- [ts] `frontend/src/components/TimerPanel.test.tsx` `mostra o total ao finalizar` — timer finalizado com 3900 s → "1h 05m"
- [ts] `frontend/src/components/TimerPanel.test.tsx` `exibe erros em um alerta` — `getByRole('alert')` com a mensagem

## Critérios de aceite

- [ ] Componente sem chamadas à api e sem estado global; só props e estado local do formulário.
- [ ] Acessível: campo com `label`, botões com nome visível.

## Fora de escopo

- Aviso de inatividade (T17), resumo (T18), estilos elaborados.

## Registro
- 2026-12-17 17:16 — iniciada (fase vermelho)
- 2026-12-17 17:17 — vermelho confirmado: 7 teste(s) obrigatório(s) falhando
- 2026-12-17 17:17 — concluída; verificação completa ok
