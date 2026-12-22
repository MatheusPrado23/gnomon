# Arquitetura — Gnomon

App desktop Windows para cronometrar o tempo gasto em cards do Jira. Sem rede no MVP; dados em SQLite local.

> Documento travado: só muda por decisão do usuário. O Claude edita apenas quando ele manda (CLAUDE.md §3.1). Mudança de decisão → novo ADR em `docs/adr/` + ajuste aqui.

## 1. Escopo

**MVP (agora)**

1. Informar o card do Jira (código no formato `PROJ-123`).
2. Iniciar, pausar, retomar e finalizar o timer de um card.
3. Pausar automaticamente após 5 minutos sem teclado/mouse (descontando o tempo ocioso) e avisar o usuário.
4. Resumo dos cards trabalhados com o tempo registrado em cada um, por período.

**Futuro (fora do MVP, mas a arquitetura já prepara)**

- Integração com o Jira: listar cards, comentar, lançar worklog automaticamente.
- Ver §11.

**Restrições**: sem conexão externa · SQLite local · Windows · Go + Wails v3 · tempo em segundos · um timer por vez.

## 2. Decisões

| ADR | Decisão |
|---|---|
| [0001](adr/0001-wails-v3-react-typescript.md) | Wails v3 + React/TypeScript |
| [0002](adr/0002-sqlite-modernc-sem-cgo.md) | SQLite via `modernc.org/sqlite` (Go puro, sem CGO) |
| [0003](adr/0003-representacao-do-tempo.md) | Durações em segundos inteiros, timestamps Unix UTC, relógio injetado |
| [0004](adr/0004-modelo-timer-segmentos.md) | Modelo Timer + Segmentos (mapeia para worklog do Jira) |
| [0005](adr/0005-um-timer-ativo-troca-finaliza.md) | Um timer ativo; iniciar outro card finaliza o atual |
| [0006](adr/0006-inatividade-desconto-aviso.md) | Inatividade: desconto do tempo ocioso, aviso e detecção de suspensão |
| [0007](adr/0007-resiliencia-heartbeat.md) | Heartbeat, recuperação após queda e pausa ao fechar |
| [0008](adr/0008-camadas-e-isolamento-do-wails.md) | Camadas internas; Wails só em `package main` |
| [0009](adr/0009-harness-tarefas-travadas-tdd.md) | Harness: tarefas travadas, TDD em fases, hooks |
| [0010](adr/0010-documentos-com-ordem-do-usuario.md) | Documentos e tarefas editáveis pelo Claude com ordem do usuário |
| [0011](adr/0011-instalador-msi-wixl-github-actions.md) | `.exe` e `.msi` em cada versão; MSI pelo `wixl` no GitHub Actions |

## 3. Camadas e regra de dependência

```
                    ┌────────────────────────────────────────────┐
                    │ package main (main.go, tray.go)            │  composição + Wails v3
                    │  - abre DB, monta serviços, registra       │  (único lugar que importa wails)
                    │    bindings, eventos, monitor, bandeja     │
                    └──────┬───────────────┬───────────────┬─────┘
                           │               │               │
              ┌────────────▼───┐   ┌───────▼───────┐  ┌────▼──────────┐
              │ internal/      │   │ internal/     │  │ internal/     │
              │ desktop        │   │ storage       │  │ idle          │
              │ (API p/ front, │   │ (SQLite)      │  │ (inatividade) │
              │  DTOs, eventos)│   └───────┬───────┘  └────┬──────────┘
              └──────┬─────────┘           │               │
                     │                     │               │
              ┌──────▼─────────┐           │               │
              │ internal/      │ ◄─ implementa as portas ──┘ (via desktop.IdleBridge)
              │ tracker        │   (Repository) por tipagem estrutural
              │ (casos de uso, │
              │  portas)       │
              └──────┬─────────┘
                     │
        ┌────────────▼───┐      ┌────────────────┐
        │ internal/      │      │ internal/clock │
        │ domain         │      │ (Clock, Fake)  │
        └────────────────┘      └────────────────┘
```

Regras (verificadas por `verificar.mjs` → etapa **arquitetura**, a partir de `.claude/harness/estrutura.json`):

| Pacote | Pode importar (internos) | Externos permitidos | Responsabilidade |
|---|---|---|---|
| `internal/clock` | — | — | `Clock` (Now), `Real`, `Fake` |
| `internal/domain` | — | — | Entidades, invariantes, cálculos puros |
| `internal/tracker` | domain, clock | — | Casos de uso; define as portas `Repository` e `Notifier` |
| `internal/storage` | domain | `modernc.org/sqlite` | Implementa `tracker.Repository` em SQLite |
| `internal/idle` | clock | `golang.org/x/sys/windows` | Detector de inatividade (Windows) e `Monitor` |
| `internal/desktop` | domain, tracker, clock | — | Serviço exposto ao frontend, DTOs, mensagens pt-BR, eventos, ponte do monitor |
| `package main` | todos | Wails v3 | Composição; sem regra de negócio |

Princípios:

- **Interfaces no consumidor** (idioma Go): `tracker` define `Repository`/`Notifier`; `desktop` define `Tracker` e `EventEmitter`; `idle` define `Detector` e `Handler`.
- **Nada em `internal/` importa Wails.** Assim `go test ./internal/...` roda no Linux/WSL sem CGO, sem GTK e sem WebView. Só `package main` depende do Wails e é checado com `GOOS=windows go vet/build`.
- **Sem `time.Now()` fora de `clock.Real`.** Todo código com tempo recebe `clock.Clock`.
- **Sem rede.** Nenhum pacote faz HTTP no MVP.

## 4. Modelo de domínio

```
Card (key: "PROJ-123")
  └── Timer (1..n por card, no máximo 1 ativo no sistema inteiro)
        status: running | paused | finished
        started_at, finished_at
        └── Segment (1..n)   ← intervalo contínuo de trabalho
              started_at, ended_at (vazio = aberto), duration_seconds, end_reason
```

- **Card**: identificado pelo código normalizado (maiúsculas, sem espaços). Regex: `^[A-Z][A-Z0-9_]{1,9}-[1-9][0-9]{0,8}$`. `title` existe no schema para o futuro (vem do Jira); o MVP não usa.
- **Timer**: uma "rodada" de trabalho num card, do iniciar ao finalizar. **Um timer finalizado vira, no futuro, um worklog no Jira.**
- **Segment**: cada trecho contínuo entre iniciar/retomar e pausar/finalizar. Tempo do timer = soma dos segmentos.

### Máquina de estados do Timer

```mermaid
stateDiagram-v2
    [*] --> running: StartTimer
    running --> paused: Pause(pause | idle | recovery | shutdown)
    paused --> running: Resume
    running --> finished: Finish(finish | switch)
    paused --> finished: Finish(finish | switch)
    finished --> [*]
```

Motivos de fim de segmento (`end_reason`): `pause` (botão), `idle` (inatividade ou suspensão), `finish` (botão finalizar), `switch` (outro card iniciado), `recovery` (app caiu), `shutdown` (app fechado).

## 5. Regras de negócio

| ID | Regra |
|---|---|
| RN-01 | O código do card é normalizado (trim + maiúsculas) e validado pela regex do §4. Inválido → `domain.ErrInvalidCardKey`. |
| RN-02 | Existe **no máximo um timer ativo** (running ou paused) em todo o sistema. Garantido no domínio/caso de uso **e** por índice único parcial no banco. |
| RN-03 | Iniciar um card **diferente** do ativo **finaliza** o ativo (motivo `switch`) e cria um timer novo para o card pedido. A UI pede confirmação antes. |
| RN-04 | Iniciar o **mesmo** card com timer pausado = retomar. Mesmo card já rodando → `tracker.ErrAlreadyRunning`. |
| RN-05 | Pausar exige timer rodando; retomar exige pausado; finalizar aceita rodando ou pausado. |
| RN-06 | Todo instante é truncado para o segundo. Duração de segmento = `ended_at − started_at` em segundos inteiros; segmentos de 0 s são válidos. |
| RN-07 | Inatividade ≥ 5 min com timer rodando → pausa com motivo `idle`, **fechando o segmento no último uso do teclado/mouse** (o ocioso não conta), nunca antes do início do segmento. |
| RN-08 | Ao pausar por inatividade, o frontend mostra um aviso persistente com o card, o horário da pausa, os minutos descontados e o botão **Retomar**. |
| RN-09 | Suspensão/hibernação: se entre duas verificações do monitor passar mais que `SuspendGap` (60 s), trata como inatividade a partir da última verificação. |
| RN-10 | Heartbeat a cada 30 s. Ao abrir o app, um timer que ficou `running` (queda, kill, falta de energia) é pausado com motivo `recovery` no último heartbeat, limitado ao intervalo `[início do segmento, agora]`. |
| RN-11 | Fechar o app com timer rodando pausa o timer (motivo `shutdown`). Com bandeja (T19), fechar a janela só esconde; sair pelo menu pausa. |
| RN-12 | Resumo por período `[de, até)`: soma, por card, a **interseção** de cada segmento com o período (segmento aberto termina em "agora"). Cards com 0 s ficam de fora. Ordena por tempo desc, depois por código asc. |
| RN-13 | Períodos: Hoje, Semana (segunda 00:00 → segunda seguinte, horário local), Mês, Tudo e Personalizado (dias inclusivos). |

## 6. Persistência

- Arquivo: `%APPDATA%\Gnomon\gnomon.db` (`os.UserConfigDir()`), com override pela variável `GNOMON_BD` (útil em desenvolvimento). Log em `gnomon.log` no mesmo diretório.
- Nome antigo: o app se chamava Apontador (`%APPDATA%\Apontador\apontador.db` e `apontador.log`). Sem `GNOMON_BD`, `desktop.PrepareDatabasePath` roda antes do log e traz esses dados: renomeia a pasta `Apontador` para `Gnomon` e, dentro dela, os arquivos `apontador.*` para `gnomon.*`, com o `-wal` e o `-shm` antes e o `.db` por último (uma migração interrompida termina na abertura seguinte). Nada é sobrescrito. Se a pasta antiga estiver em uso, o app roda nela nesta execução (`ErrLegacyDataNotMoved`) e tenta de novo na próxima. O `singleInstanceID` continua `dev.apontador.app`, para que um Apontador aberto e um Gnomon nunca abram os mesmos dados juntos.
- Driver `modernc.org/sqlite` (nome `sqlite`), `SetMaxOpenConns(1)`, pragmas: `journal_mode=WAL`, `foreign_keys=ON`, `busy_timeout=5000`, `synchronous=NORMAL`.
- Migrations: arquivos `internal/storage/migrations/NNNN_nome.sql` embutidos com `embed`, versão em `PRAGMA user_version`, cada migration numa transação.
- Timestamps: `INTEGER` com segundos Unix UTC. Durações: `INTEGER` em segundos.

### Schema v1 (`0001_initial.sql`)

```sql
CREATE TABLE cards (
    key        TEXT PRIMARY KEY,                 -- código normalizado, ex.: PROJ-123
    title      TEXT NOT NULL DEFAULT '',         -- reservado para a integração com o Jira
    created_at INTEGER NOT NULL                  -- unix s UTC
);

CREATE TABLE timers (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    card_key    TEXT    NOT NULL REFERENCES cards(key),
    status      TEXT    NOT NULL CHECK (status IN ('running', 'paused', 'finished')),
    started_at  INTEGER NOT NULL,
    finished_at INTEGER,
    CHECK ((status = 'finished') = (finished_at IS NOT NULL))
);
-- RN-02: no máximo um timer ativo
CREATE UNIQUE INDEX ux_timers_one_active ON timers ((status <> 'finished')) WHERE status <> 'finished';
CREATE INDEX ix_timers_card ON timers (card_key);

CREATE TABLE segments (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    timer_id         INTEGER NOT NULL REFERENCES timers(id) ON DELETE CASCADE,
    started_at       INTEGER NOT NULL,
    ended_at         INTEGER,
    duration_seconds INTEGER,
    end_reason       TEXT CHECK (end_reason IN ('pause', 'idle', 'finish', 'switch', 'recovery', 'shutdown')),
    CHECK ((ended_at IS NULL) = (duration_seconds IS NULL)),
    CHECK ((ended_at IS NULL) = (end_reason IS NULL)),
    CHECK (ended_at IS NULL OR ended_at >= started_at),
    CHECK (duration_seconds IS NULL OR duration_seconds = ended_at - started_at)
);
-- no máximo um segmento aberto por timer
CREATE UNIQUE INDEX ux_segments_one_open ON segments (timer_id) WHERE ended_at IS NULL;
CREATE INDEX ix_segments_period ON segments (started_at, ended_at);

CREATE TABLE app_state (
    key   TEXT PRIMARY KEY,                      -- ex.: heartbeat_at
    value TEXT NOT NULL
);
```

Consulta de resumo (interseção com o período): segmentos com `started_at < :to AND (ended_at IS NULL OR ended_at > :from)`, unidos a `timers` para obter `card_key`. O recorte e a soma acontecem em `domain.Summarize`, que é puro e testado sem banco.

## 7. Fluxos

### 7.1 Iniciar card com outro ativo (RN-03)

```mermaid
sequenceDiagram
    participant UI as Frontend
    participant D as desktop.TimerService
    participant T as tracker.Service
    participant R as storage.Store
    UI->>UI: confirma "vai finalizar PROJ-1"
    UI->>D: Start("proj-2")
    D->>T: Start(ctx, "proj-2")
    T->>T: ParseCardKey → PROJ-2
    T->>R: ActiveTimer() → PROJ-1 (running)
    T->>T: timer.Finish(now, switch)
    T->>R: SaveTimer(PROJ-1)
    T->>R: EnsureCard(PROJ-2) + CreateTimer(novo)
    T-->>D: Snapshot(PROJ-2 running)
    T--)D: Notifier.TimerChanged
    D-->>UI: ActiveTimer DTO
```

### 7.2 Inatividade (RN-07, RN-08, RN-09)

```mermaid
sequenceDiagram
    participant M as idle.Monitor (goroutine, a cada 5 s)
    participant B as desktop.IdleBridge
    participant T as tracker.Service
    participant UI as Frontend
    M->>M: IdleDuration() = 5m03s ≥ 5m
    M->>B: OnIdle(lastActivity = now − 5m03s)
    B->>T: PauseForIdle(ctx, lastActivity)
    T->>T: pausedAt = max(início do segmento, lastActivity)
    T->>T: timer.Pause(pausedAt, idle) + SaveTimer
    T--)UI: evento timer:changed
    T--)UI: evento timer:idle-paused {cardKey, pausedAt, idleSeconds}
    UI->>UI: aviso "pausado por inatividade às 14:32 (5 min descontados) [Retomar]"
```

### 7.3 Abertura do app (RN-10)

`main` → `storage.Open` (migra) → `tracker.Recover` (fecha segmento órfão no heartbeat) → registra serviços Wails → inicia `idle.Monitor` → abre janela. O frontend consulta `Active()` e, se `lastEndReason = recovery`, mostra "o app foi encerrado inesperadamente; timer pausado às HH:MM".

## 8. Contrato Go ↔ Frontend

Serviço registrado no Wails: **`desktop.TimerService`** (bindings gerados por `wails3 generate bindings` em `frontend/bindings/`, nunca editados à mão).

| Método | Retorno | Observação |
|---|---|---|
| `Start(cardKey string)` | `ActiveTimer` | RN-01, RN-03, RN-04 |
| `Pause()` | `ActiveTimer` | |
| `Resume()` | `ActiveTimer` | |
| `Finish()` | `ActiveTimer` | retorna o timer finalizado (`active=false`, `status=finished`, total) |
| `Active()` | `ActiveTimer` | `active=false` e campos zerados se não houver |
| `Summary(req SummaryRequest)` | `SummaryView` | |
| `DailySummary(req SummaryRequest)` | `DailySummaryView` | mesmo período do `Summary`; tempo por card em cada dia local, com o segmento que cruza a meia-noite dividido entre os dias; dias sem tempo ficam de fora; dia mais recente primeiro |
| `RecentTimers(limit int)` | `[]RecentTimer` | últimos timers finalizados com tempo > 0, do mais recente ao mais antigo; `limit` vai até 50 |

DTOs (JSON camelCase; instantes como segundos Unix):

```go
type ActiveTimer struct {
    Active         bool   `json:"active"`
    TimerID        int64  `json:"timerId"`
    CardKey        string `json:"cardKey"`
    Status         string `json:"status"`         // running | paused | finished | ""
    ElapsedSeconds int64  `json:"elapsedSeconds"` // no instante da resposta
    RunningSince   int64  `json:"runningSince"`   // início do segmento aberto; 0 se não está rodando
    LastEndReason  string `json:"lastEndReason"`  // motivo do último segmento fechado
}
type SummaryRequest struct {
    Period string `json:"period"` // today | week | month | all | custom
    From   string `json:"from"`   // YYYY-MM-DD (só custom), inclusivo
    To     string `json:"to"`     // YYYY-MM-DD (só custom), inclusivo
}
type CardTotal struct {
    CardKey string `json:"cardKey"`
    Seconds int64  `json:"seconds"`
}
type SummaryView struct {
    From         int64       `json:"from"`
    To           int64       `json:"to"`
    TotalSeconds int64       `json:"totalSeconds"`
    Cards        []CardTotal `json:"cards"`
}
type DayTotal struct {
    Date         string      `json:"date"`         // YYYY-MM-DD, dia local
    TotalSeconds int64       `json:"totalSeconds"`
    Cards        []CardTotal `json:"cards"`
}
type DailySummaryView struct {
    From int64      `json:"from"`
    To   int64      `json:"to"`
    Days []DayTotal `json:"days"` // dia mais recente primeiro
}
type RecentTimer struct {
    TimerID    int64  `json:"timerId"`
    CardKey    string `json:"cardKey"`
    FinishedAt int64  `json:"finishedAt"` // instante em que foi finalizado
    Seconds    int64  `json:"seconds"`    // soma dos segmentos
}
type IdlePausedEvent struct {
    CardKey     string `json:"cardKey"`
    PausedAt    int64  `json:"pausedAt"`
    IdleSeconds int64  `json:"idleSeconds"`
}
```

Erros: `desktop` converte erros conhecidos em mensagens pt-BR (ex.: "Código de card inválido. Use o formato PROJ-123."); erro desconhecido vira "Erro inesperado. Detalhes no log." e o original vai para o log.

Eventos (Go → frontend):

| Evento | Payload | Quando |
|---|---|---|
| `timer:changed` | `ActiveTimer` | após qualquer mudança de estado (comando, inatividade, recuperação, bandeja) |
| `timer:idle-paused` | `IdlePausedEvent` | pausa por inatividade |

## 9. Frontend

```
frontend/src/
├── main.tsx              # bootstrap React
├── App.tsx               # cabeçalho com logo, abas Timer | Resumo + IdleBanner
├── styles.css            # tema visual: tokens de cor e tipografia, layout para a janela 480×840 (mínimo 420×640)
├── api/                  # ÚNICO lugar que importa bindings/ e @wailsio/runtime
│   ├── types.ts          # tipos TS espelhando os DTOs
│   └── timer.ts          # funções async + inscrição em eventos (retorna unsubscribe)
├── lib/                  # funções puras
│   ├── format.ts         # formatClock (HH:MM:SS), formatHuman (1h 05m), formatFinishedAt (Hoje, 14:32), formatDayLabel (Ontem)
│   └── cardKey.ts        # normalizeCardKey (espelha a regex do Go, só para feedback imediato)
├── hooks/
│   ├── useElapsed.ts     # cronômetro ao vivo sem depender do backend a cada segundo
│   └── useActiveTimer.ts # estado do timer + comandos + evento timer:changed
├── components/
│   ├── Icons.tsx         # ícones SVG decorativos (aria-hidden), fora do nome acessível
│   ├── TimerPanel.tsx    # entrada do card com dica, cartão do timer (estado, tempo, mostrador, ações), confirmação de troca
│   ├── RecentTimers.tsx  # últimos timers finalizados + "Ver resumo"
│   ├── IdleBanner.tsx    # aviso de pausa por inatividade com "Retomar"
│   └── SummaryView.tsx   # seletor de período, total, tempo por card e apontamentos por dia
└── test/setup.ts         # jest-dom para Vitest
```

- O backend é a autoridade: o frontend valida o código só para habilitar o botão.
- Cronômetro: `elapsed = elapsedSeconds + (agora − instante da resposta)`, atualizado a cada 1 s com `setInterval`. Não há evento de "tick" vindo do Go.
- Componentes de apresentação recebem props; os hooks concentram estado e chamadas à `api/`. Testes mockam `src/api` com `vi.mock`.

## 10. Estratégia de testes

| Camada | Tipo | Ferramentas | Observação |
|---|---|---|---|
| domain | unidade pura | `testing`, table-driven | cobertura ≥ 90% |
| clock | unidade | `testing` | |
| tracker | unidade com fakes | fakes escritos à mão (`fakes_test.go`) | relógio `clock.Fake`; cobertura ≥ 85% |
| storage | integração com SQLite real | `t.TempDir()` | sem mocks de banco; cobertura ≥ 75% |
| idle | unidade | detector/handler fakes + `clock.Fake` | `Tick()` é síncrono; o arquivo `_windows.go` só é compilado (`GOOS=windows go vet`) |
| desktop | unidade com fakes | fakes de `Tracker` e `EventEmitter` | cobertura ≥ 75% |
| frontend | unidade/componente | Vitest + Testing Library + jsdom | consultas por papel/texto; `vi.useFakeTimers` |
| main/tray | manual | checklist da tarefa | código fino, só composição |

Sem bibliotecas de asserção ou mock em Go (só a stdlib). Testes com tempo nunca dormem: usam `clock.Fake`.

## 11. Preparação para a integração com o Jira (futuro)

Nada disso entra no MVP, mas as decisões acima deixam o caminho aberto:

- **Novo adaptador `internal/jira`** (HTTP), único pacote com rede, exigirá ADR e liberação na estrutura.
- **Timer finalizado → worklog**: `started = timers.started_at`, `timeSpentSeconds = soma dos segmentos`. O motivo `switch`/`finish` já distingue finalizações automáticas.
- **Fila de sincronização (outbox)**: futura tabela `worklog_sync(timer_id, status, attempts, last_error, jira_worklog_id)` preenchida ao finalizar, processada quando houver rede. O caso de uso de finalizar não muda.
- **Título do card**: `cards.title` já existe; será preenchido pela listagem do Jira.
- **Credenciais**: token no Windows Credential Manager, nunca no SQLite.

## 12. Riscos e pontos de atenção

- **API do Wails v3**: a v3 é recente. O código Wails fica só em `main.go`/`tray.go`, então ajustes de API não espalham. Siga o que o `wails3 init` gerar e a documentação da versão instalada.
- **`GetLastInputInfo`** conta só a sessão do usuário atual e usa tick de 32 bits (volta a zero a cada ~49,7 dias): o cálculo usa subtração `uint32` (testada com valores que dão a volta).
- **Relógio do sistema alterado manualmente** pode gerar segmentos estranhos; o domínio rejeita tempo fora de ordem (`ErrTimeOutOfOrder`) e o tracker limita os instantes ao intervalo válido.
- **Duas instâncias** gravando o mesmo banco: evitado com a opção de instância única do Wails (T13).
