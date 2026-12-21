# T17 — frontend: IdleBanner

- **Status:** concluida
- **Depende de:** T14
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Mostrar o aviso persistente de pausa por inatividade com o botão "Retomar" (RN-08).

## Contexto

`docs/arquitetura.md` §5 (RN-07, RN-08), §7.2 e §8 (evento `timer:idle-paused`); ADR-0006.

## Especificação

```ts
interface IdleBannerProps {
  onResume(): Promise<void> | void
}
```

- Inscreve-se em `onIdlePaused` (de `../api/timer`) ao montar e cancela ao desmontar.
- Ao receber o evento, mostra um elemento `role="status"` com: o card, o horário da pausa (`HH:MM` local de `pausedAt`, via `Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' })`) e os minutos descontados (`Math.round(idleSeconds / 60)`). Exemplo: "Timer de PROJ-1 pausado por inatividade às 14:32. 5 min não foram contados."
- Botões **"Retomar"** (chama `onResume` e esconde o aviso) e **"Dispensar"** (só esconde).
- Um novo evento substitui o aviso anterior.

## Arquivos permitidos

- `frontend/src/components/IdleBanner.tsx`
- `frontend/src/components/IdleBanner.test.tsx`
- `frontend/src/test/setup.ts`

## Testes obrigatórios

- [ts] `frontend/src/components/IdleBanner.test.tsx` `não mostra nada sem evento` — `queryByRole('status')` nulo
- [ts] `frontend/src/components/IdleBanner.test.tsx` `aparece quando chega o evento de inatividade` — contém o código do card
- [ts] `frontend/src/components/IdleBanner.test.tsx` `informa quantos minutos foram descontados` — `idleSeconds: 310` → "5 min"
- [ts] `frontend/src/components/IdleBanner.test.tsx` `Retomar chama a retomada e esconde o aviso` — `onResume` chamado; aviso some
- [ts] `frontend/src/components/IdleBanner.test.tsx` `Dispensar esconde o aviso sem retomar` — `onResume` não chamado
- [ts] `frontend/src/components/IdleBanner.test.tsx` `cancela a inscrição ao desmontar` — unsubscribe chamado

## Critérios de aceite

- [ ] O teste de horário não depende do fuso da máquina (calcule o esperado com o mesmo `Intl.DateTimeFormat` ou verifique só o card e os minutos).

## Fora de escopo

- Notificação nativa do Windows (futuro).
- Retomada automática.

## Registro
- 2026-12-17 17:22 — iniciada (fase vermelho)
- 2026-12-17 17:23 — vermelho confirmado: 6 teste(s) obrigatório(s) falhando
- 2026-12-17 17:25 — concluída; verificação completa ok
