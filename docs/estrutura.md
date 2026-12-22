# Estrutura travada

Toda a árvore do projeto é fechada. A fonte de verdade é `.claude/harness/estrutura.json`, e este documento é o espelho legível dela.
O que está fora da estrutura não pode ser criado pelo Claude (hook `guarda-edicao`) e reprova a verificação (etapa **estrutura**).

Marcas: **[protegido]** só o usuário edita. **[com ordem]** o Claude edita sem precisar de tarefa ativa, mas só quando o usuário manda (CLAUDE.md §3.1). Em tarefas, o hook ainda recusa mudanças no Status e no Registro.

```
apontador/
├── CLAUDE.md                     # regras para o Claude Code               [com ordem]
├── README.md                     # como usar/rodar                         [com ordem]
├── LICENSE                       # licença MIT                             [com ordem]
├── .gitignore
├── .claude/                      # harness: settings, hooks, CLI, testes   [protegido]
├── .github/workflows/*.yml       # CI e publicação de versões (T32)
├── docs/                         # arquitetura, ADRs, estrutura, tarefas   [com ordem]
├── go.mod
├── go.sum                        # gerado pelo go                          [protegido]
├── Taskfile.yml                  # gerado pelo wails3 init
├── main.go                       # composição + Wails v3
├── tray.go                       # bandeja do sistema (T19)
├── build/**                      # gerado pelo wails3 init (ícones, manifestos, Taskfiles por SO)
├── build/windows/msi/gnomon.wxs  # definição do instalador MSI, lida pelo wixl (T32)
├── internal/
│   ├── clock/*.go
│   ├── domain/*.go
│   ├── tracker/*.go
│   ├── storage/*.go
│   ├── storage/migrations/*.sql
│   ├── idle/*.go
│   └── desktop/*.go
└── frontend/
    ├── index.html
    ├── package.json
    ├── package-lock.json         # gerado pelo npm                         [protegido]
    ├── tsconfig*.json
    ├── vite.config.ts            # inclui a configuração do Vitest
    ├── public/**
    ├── bindings/**               # gerado por `wails3 generate bindings`   [protegido]
    └── src/
        ├── main.tsx
        ├── App.tsx
        ├── App.test.tsx
        ├── styles.css
        ├── vite-env.d.ts
        ├── test/setup.ts
        ├── api/*.ts
        ├── lib/*.ts
        ├── hooks/*.ts | *.tsx
        └── components/*.tsx
```

Ignorados (não contam na estrutura e não podem ser editados à mão): `.git/`, `node_modules/`, `frontend/dist/`, `bin/`, `build/bin/`, `.task/`, `*.db*`, `*.log`, `*.exe`, `*.msi`, `*.syso`, `.idea/`, `.vscode/`, `.claude/settings.local.json`.

## Pacotes Go fixos

Não existem `utils`, `common`, `helpers` ou `models` genéricos. Um pacote novo exige ADR. Responsabilidades e dependências permitidas estão em [arquitetura.md §3](arquitetura.md#3-camadas-e-regra-de-dependência).

## Dependências permitidas

| Ecossistema | Pacotes |
|---|---|
| Go | `github.com/wailsapp/wails/v3`, `modernc.org/sqlite`, `golang.org/x/sys` (só `windows`) |
| npm | `react`, `react-dom`, `@wailsio/runtime`, `@types/react`, `@types/react-dom`, `@vitejs/plugin-react`, `typescript`, `vite`, `vitest`, `jsdom`, `@testing-library/react`, `@testing-library/dom`, `@testing-library/jest-dom`, `@testing-library/user-event` |

Dependências indiretas (transitivas) são livres. Só as diretas são controladas: o `go.mod` sem `// indirect` e as `dependencies`/`devDependencies` do `package.json`.

## Como mudar a estrutura

A decisão e o passo 2 são só do usuário. Os passos 1, 3 e 4 o Claude pode fazer quando o usuário mandar.

1. Escreva um ADR em `docs/adr/` explicando o porquê.
2. Edite `.claude/harness/estrutura.json` (`permitidos`, `dependencias`, `arquitetura` e `cobertura`).
3. Atualize este documento e, se for o caso, `docs/arquitetura.md`.
4. Ajuste as tarefas afetadas em `docs/tarefas/`.
5. Rode `node .claude/harness/verificar.mjs` e confirme que passa.
