# Tarefas travadas

Cada arquivo `Tnn-slug.md` é um contrato fechado: diz o que fazer, **quais arquivos** podem ser tocados e **quais testes** (nomes exatos) provam que está pronto.
O ciclo é controlado por `node .claude/harness/tarefa.mjs` e aplicado pelos hooks em `.claude/settings.json`.

## Ciclo

```
pendente ──iniciar──► vermelho ──vermelho──► verde ──concluir──► concluida
                     (só testes)            (implementação)
tarefas sem TDD:  pendente ──iniciar──► verde ──concluir──► concluida
validação manual: ... verde ──concluir──► (aguarda) ──concluir --aprovado-por-humano──► concluida
```

| Comando | Quem roda | O que verifica |
|---|---|---|
| `tarefa.mjs status` | qualquer um | — |
| `tarefa.mjs atual` | qualquer um | — |
| `tarefa.mjs iniciar [Tnn]` | Claude, **quando o usuário pedir** | nenhuma outra ativa; dependências concluídas |
| `tarefa.mjs vermelho` | Claude | todos os testes obrigatórios existem e falham |
| `tarefa.mjs concluir` | Claude | testes obrigatórios passam + `verificar.mjs` completo |
| `tarefa.mjs concluir --aprovado-por-humano` | **usuário** | idem, mais a confirmação da validação manual |
| `tarefa.mjs reabrir Tnn [--fase verde]` | **usuário** | volta uma concluída para `vermelho` (padrão) ou `verde` |

Sem ID, `iniciar` pega a próxima tarefa pendente com dependências concluídas, na ordem numérica.
A T19 (bandeja) é opcional: para pulá-la, rode `iniciar T20` depois da T18.

## Mapa

| ID | Tarefa | Depende | TDD | Manual |
|---|---|---|---|---|
| T01 | Scaffold Wails v3 + React/TS + ferramentas de teste | — | não | não |
| T02 | `clock`: relógio real e fake | T01 | sim | não |
| T03 | `domain`: código do card | T01 | sim | não |
| T04 | `domain`: Timer e Segmentos | T03 | sim | não |
| T05 | `domain`: períodos e resumo | T04 | sim | não |
| T06 | `tracker`: portas e comandos do timer | T02, T05 | sim | não |
| T07 | `tracker`: inatividade, heartbeat, recuperação, encerramento | T06 | sim | não |
| T08 | `tracker`: consulta de resumo | T06 | sim | não |
| T09 | `storage`: abertura, pragmas e migrations | T05 | sim | não |
| T10 | `storage`: repositório | T08, T09 | sim | não |
| T11 | `idle`: detector Windows e monitor | T02 | sim | não |
| T12 | `desktop`: serviço do frontend, DTOs, erros, eventos | T07, T08, T11 | sim | não |
| T13 | `main.go`: composição Wails v3 e bindings | T10, T12 | não | **sim** |
| T14 | frontend: `lib` e camada `api` | T13 | sim | não |
| T15 | frontend: hooks `useElapsed` e `useActiveTimer` | T14 | sim | não |
| T16 | frontend: `TimerPanel` | T15 | sim | não |
| T17 | frontend: `IdleBanner` | T14 | sim | não |
| T18 | frontend: `SummaryView` e `App` | T16, T17 | sim | não |
| T19 | Bandeja do sistema (opcional) | T18 | não | **sim** |
| T20 | Aceite do MVP no Windows + README | T18 | não | **sim** |
| T21 | Ajustes pós-MVP: metadados do executável e limpezas | T20 | não | **sim** |
| T22 | `domain`: resumo por dia e timer finalizado | T21 | sim | não |
| T23 | `storage` e `tracker`: timers recentes e resumo por dia | T22 | sim | não |
| T24 | `desktop` e `api`: contrato de recentes e resumo por dia | T23 | sim | não |
| T25 | frontend: tema visual, cabeçalho, abas e aviso de inatividade | T21 | sim | não |
| T26 | frontend: `TimerPanel` no layout novo | T25 | sim | não |
| T27 | frontend: últimos apontamentos na aba Timer | T24, T26 | sim | não |
| T28 | frontend: Resumo no layout novo, apontamentos por dia e aceite visual | T27 | sim | **sim** |
| T29 | Janela maior e rolagem só nos últimos apontamentos | T28 | sim | **sim** |
| T30 | Metadados com o nome do app e MSI de teste | T29 | não | **sim** |
| T31 | Novo nome (Gnomon) e ícone do relógio de sol | T30 | sim | **sim** |
| T32 | Instalador MSI definitivo e publicação pelo GitHub Actions | T31 | não | **sim** |

## Formato (validado por `.claude/harness/testes/tarefas.test.mjs`)

```markdown
# Tnn — Título

- **Status:** pendente | vermelho | verde | concluida
- **Depende de:** — | T01, T02
- **TDD:** sim | não
- **Validação manual:** sim | não
- **Shell de arquivos:** bloqueado | liberado

## Objetivo
## Contexto            (opcional)
## Especificação       (opcional)
## Arquivos permitidos
- `caminho/ou/glob`
## Testes obrigatórios
- [go] `internal/pacote` `TestNome_Exato` — o que verifica
- [ts] `frontend/src/x.test.ts` `título exato do it()` — o que verifica
## Critérios de aceite
## Fora de escopo
## Registro            (sempre a última seção; o CLI acrescenta linhas aqui)
```

Regras do formato:
- IDs sequenciais, dependências apenas para tarefas anteriores.
- Arquivos permitidos dentro de `docs/estrutura.md` e nunca protegidos.
- Todo teste obrigatório aponta para um arquivo de teste listado na própria tarefa.

## Editando tarefas

O usuário edita o `.md` direto. O Claude cria ou edita tarefas **só quando o usuário manda** (CLAUDE.md §3.1). Quando ele edita, o hook `guarda-edicao` simula a edição antes de aplicar e recusa:
- mudança no **Status** ou no **Registro**, que são do CLI (nem com ordem: o status muda por `iniciar`/`vermelho`/`concluir`/`reabrir`);
- tarefa nova que não nasça `pendente` e com o Registro vazio;
- resultado fora do formato acima.

Tarefa nova entra também no **Mapa** acima. Depois de qualquer edição, rode `node .claude/harness/verificar.mjs`: o autoteste do harness valida formato, IDs, dependências e arquivos permitidos.
