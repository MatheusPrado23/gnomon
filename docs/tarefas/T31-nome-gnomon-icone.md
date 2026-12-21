# T31 — Novo nome (Gnomon) e ícone do relógio de sol

- **Status:** concluida
- **Depende de:** T30
- **TDD:** sim
- **Validação manual:** sim
- **Shell de arquivos:** liberado

## Objetivo

Trocar o nome do app de Apontador para **Gnomon** em tudo o que o usuário vê, levar os dados para `%APPDATA%\Gnomon` sem perder nada e trocar o ícone padrão do Wails pelo ícone do relógio de sol. Esta tarefa vem antes do MSI definitivo (T32), porque o instalador fixa o nome e a pasta.

## Contexto

- O usuário escolheu o nome e o ícone em 21/12/2026. O nome é escrito sem acento. O ícone é o conceito B do quadro de design (https://claude.ai/artifact/HUSp6hYteMAunShGE53ThR, quadro `Icone.dc.html`, conceito `relogio-de-sol`): um quadrado arredondado `#087d73` com a placa, o semicírculo do mostrador, as marcas de hora em leque, a sombra translúcida e a lâmina escura `#135a50`.
- Hoje o banco fica em `%APPDATA%\Apontador\apontador.db`, o log em `apontador.log` na mesma pasta, e `APONTADOR_DB` troca o caminho (`internal/desktop/paths.go`). O banco usa WAL. Depois de uma queda, o `apontador.db-wal` pode guardar dados que ainda não estão no `.db`, e o SQLite só acha o WAL pelo nome do banco.
- `main.go` resolve o caminho e abre o log, o que cria a pasta, **antes** do `application.New`, que é quem segura a instância única. Por isso a migração roda antes desse controle e precisa aguentar a pasta antiga em uso.
- O `singleInstanceID` (`dev.apontador.app`) **não muda**. Com o mesmo ID, um Gnomon aberto enquanto um Apontador antigo está rodando é tratado como segunda instância: só traz a janela antiga para frente, em vez de abrir o mesmo banco ao mesmo tempo. O identificador do produto (`build/config.yml` e o manifesto) passa a `dev.gnomon.app`.
- `wails3 build` roda a task `common:generate:icons`, que gera o `build/windows/icon.ico` a partir do `appicon.png` sempre que o PNG muda, e também na primeira vez numa cópia nova do repositório. Isso apagaria os 16 e 24 px desenhados à mão. O `wails3 generate icons` deixa de gerar o `.ico` com `-windowsfilename ""`; ele só dá erro se o `.ico` e o `.icns` ficarem os dois sem nome.
- O módulo Go continua `apontador`. Mudar exigiria gerar de novo os bindings (`frontend/bindings/apontador/...`) e trocar todos os imports, sem efeito para quem usa o app. Vale o mesmo para o `name` do `frontend/package.json`.
- O ambiente não tem um programa que transforme SVG em imagem. O PNG e o ICO saem de um script fora do repositório (scratchpad), escrito só com a biblioteca padrão (Go ou Python), sem dependência nova. Por isso o shell de arquivos fica liberado. Ele também serve para o `.syso` do build de teste.

## Especificação

1. **Pasta de dados (`internal/desktop/paths.go`)**
   - `ResolveDatabasePath` passa a ler `GNOMON_BD` e a usar `<userConfigDir>/Gnomon/gnomon.db`. A assinatura não muda. `APONTADOR_DB` deixa de ser lido.
   - Nova função `PrepareDatabasePath(getenv func(string) string, userConfigDir func() (string, error), rename func(oldpath, newpath string) error) (string, error)`. Ela resolve o caminho como `ResolveDatabasePath`. Quando o caminho é o padrão (sem `GNOMON_BD`), antes de devolvê-lo ela traz os dados antigos:
     - se `<cfg>/Gnomon` não existe e `<cfg>/Apontador` é uma pasta, renomeia a pasta inteira para `<cfg>/Gnomon`;
     - dentro de `<cfg>/Gnomon`, se `gnomon.db` não existe e `apontador.db` existe, renomeia `apontador.db-wal` e `apontador.db-shm` (os que existirem) e **por último** `apontador.db`. Com essa ordem, uma migração interrompida termina na abertura seguinte sem separar o banco do WAL;
     - `apontador.log` vira `gnomon.log`, se o novo ainda não existe;
     - se as duas pastas existem, não mexe em nada e vale a nova;
     - se nenhuma existe, não cria nada. O `storage` cria a pasta depois.
   - Se renomear a pasta falhar, a função devolve o caminho antigo (`<cfg>/Apontador/apontador.db`) junto com um erro que envolve o novo sentinela `ErrLegacyDataNotMoved`. O app segue nesta execução com a pasta antiga e tenta de novo na próxima. As outras falhas, como não ter `userConfigDir`, continuam fatais.
   - Com `GNOMON_BD` definido, não há migração e a pasta antiga fica intacta.
2. **`main.go`**
   - Chama `PrepareDatabasePath(os.Getenv, os.UserConfigDir, os.Rename)` antes de abrir o log. `ErrLegacyDataNotMoved` não encerra o app: o erro vai para o log assim que ele abre.
   - `Name` e `Title` passam a `Gnomon`, e `logFileName` a `gnomon.log`.
   - `singleInstanceID` continua `dev.apontador.app`, com um comentário que explica o motivo.
3. **Bandeja (`tray.go`)**: os textos passam a `Gnomon: PROJ-1 01:02 (rodando)`, `Gnomon: PROJ-1 (pausado)` e `Gnomon: sem timer`.
4. **Frontend**
   - O cabeçalho (`App.tsx`) e o `<title>` de `frontend/index.html` mostram `Gnomon`.
   - O `LogoIcon` desenha o relógio de sol nas cores do ícone (placa, semicírculo, sombra e lâmina, sem as marcas de hora) dentro da caixa verde do `.logo`. Ele continua decorativo e respeitando a prop `size`.
5. **Ícone**
   - `build/appicon.svg`: a fonte do ícone, o SVG do conceito B (`viewBox="0 0 64 64"`).
   - `build/appicon.png`: 1024×1024, gerado a partir do SVG.
   - `build/windows/icon.ico`: 16, 24, 32, 48, 64 e 256 px, cada um gravado em PNG. Em 16 e 24 px vai a versão simples, sem as marcas de hora.
   - `build/Taskfile.yml`: `common:generate:icons` deixa de gerar o `windows/icon.ico` (`-windowsfilename ""` e o `.ico` sai de `generates`).
   - `build/darwin/icons.icns`: a task de ícones o regenera a partir do PNG novo, e ele entra no commit assim, para que um `wails3 build` depois não suje o git (ordem do usuário em 21/12/2026).
6. **Metadados e build**
   - `build/config.yml`: `productName` e `companyName` passam a `Gnomon`, e `productIdentifier` a `dev.gnomon.app`.
   - `build/windows/info.json`: `CompanyName`, `FileDescription` e `ProductName` passam a `Gnomon`.
   - `build/windows/wails.exe.manifest`: `assemblyIdentity` passa a `dev.gnomon.app`.
   - `Taskfile.yml`: `APP_NAME: "gnomon"`, o que gera `bin\gnomon.exe`.
   - O copyright, a descrição e a versão (`0.1.0`) não mudam.
7. **Documentos** (ordem do usuário em 21/12/2026)
   - `README.md`: o novo nome e os novos caminhos (`%APPDATA%\Gnomon\gnomon.db`, `gnomon.log`, `GNOMON_BD` e `bin\gnomon.exe`), mais uma nota sobre a migração automática da pasta antiga.
   - `docs/arquitetura.md`: o título e a §6.
8. **Build de teste**: um `.exe` oficial gerado no WSL como na T30 (frontend, `wails3 generate syso`, `go build` com as flags de produção e o `.syso` apagado logo depois). Gravado direto em Downloads, ele foi posto em quarentena pelo antivírus. Por isso, por ordem do usuário em 21/12/2026, ele vai num MSI de teste (`gnomon-0.1.0-teste.msi` em Downloads), gerado com o `wixl` fora do repositório como na T30. O MSI instala por usuário em `%LocalAppData%\Programs\Gnomon`, com um `UpgradeCode` só de teste, diferente do da T32, para não mexer no Apontador instalado.

## Arquivos permitidos

- `internal/desktop/paths.go`
- `internal/desktop/paths_test.go`
- `main.go`
- `tray.go`
- `frontend/index.html`
- `frontend/src/App.tsx`
- `frontend/src/App.test.tsx`
- `frontend/src/components/Icons.tsx`
- `frontend/src/components/Icons.test.tsx`
- `frontend/src/styles.css`
- `build/appicon.svg`
- `build/appicon.png`
- `build/windows/icon.ico`
- `build/Taskfile.yml`
- `build/config.yml`
- `build/windows/info.json`
- `build/windows/wails.exe.manifest`
- `build/darwin/icons.icns`
- `Taskfile.yml`
- `README.md`
- `docs/arquitetura.md`

## Testes obrigatórios

- [go] `internal/desktop` `TestResolveDatabasePath_DefaultAndOverride` — o teste atual, com as expectativas novas: o padrão é `<cfg>/Gnomon/gnomon.db`, o override vem de `GNOMON_BD` e `APONTADOR_DB` é ignorado
- [go] `internal/desktop` `TestPrepareDatabasePath_MovesLegacyData` — em pastas temporárias: só com a pasta antiga (`.db`, `-wal`, `-shm` e log), ela vira `Gnomon` com os arquivos renomeados e o conteúdo intacto; com as duas pastas, nada muda; sem nenhuma, nada é criado; uma migração interrompida (`Gnomon` com `apontador.db` e `gnomon.db-wal`) termina
- [go] `internal/desktop` `TestPrepareDatabasePath_OverrideSkipsMigration` — com `GNOMON_BD`, devolve o override e a pasta antiga fica intacta
- [go] `internal/desktop` `TestPrepareDatabasePath_KeepsLegacyPathWhenMoveFails` — com um `rename` que falha, devolve `<cfg>/Apontador/apontador.db` e um erro com `ErrLegacyDataNotMoved`, e nada é criado em `<cfg>/Gnomon`
- [ts] `frontend/src/App.test.tsx` `exibe o título Gnomon` — substitui `exibe o título Apontador`: o heading de nome Gnomon aparece

## Critérios de aceite

Automáticos:
- [ ] Os testes atuais de `paths_test.go`, `App.test.tsx` e `Icons.test.tsx` continuam passando, com a mesma intenção. Só mudam os valores ligados ao nome: Apontador vira Gnomon, e `APONTADOR_DB` vira `GNOMON_BD`. Isso vale também para `exibe a marca com o subtítulo Controle de tempo`.
- [ ] O `build/windows/icon.ico` tem as entradas de 16, 24, 32, 48, 64 e 256 px, e o `build/appicon.png` tem 1024×1024.
- [ ] No WSL, `wails3 task common:generate:icons` roda sem alterar o `build/windows/icon.ico`.
- [ ] Nenhum texto que o usuário vê fica com Apontador: janela, cabeçalho, bandeja, título da página e metadados do `.exe`.
- [ ] `node .claude/harness/tarefa.mjs concluir` passa a verificação completa (cobertura e build Windows).
- [ ] Depois do build de teste, o `git status` mostra só arquivos da lista, e não sobra `.syso` na raiz.

Manuais (o usuário, no Windows):
- [ ] Antes do teste, sair do Apontador pela bandeja e copiar `%APPDATA%\Apontador` como backup.
- [ ] Instalar o `gnomon-0.1.0-teste.msi`. Na primeira abertura do Gnomon, `%APPDATA%\Apontador` vira `%APPDATA%\Gnomon`, com `gnomon.db` e `gnomon.log`, e os apontamentos antigos aparecem nos recentes e no Resumo.
- [ ] Com um Apontador antigo aberto, abrir o Gnomon só traz a janela do Apontador para frente e não abre uma segunda janela.
- [ ] O ícone novo aparece na janela, na barra de tarefas (temas claro e escuro), no Alt+Tab e na bandeja, nítido em 16 px. O título da janela e o texto da bandeja dizem Gnomon.
- [ ] Propriedades → Detalhes do `.exe` mostra Gnomon como produto e empresa.

O usuário confirma com `node .claude/harness/tarefa.mjs concluir --aprovado-por-humano`.

## Fora de escopo

- O MSI e a publicação pelo GitHub Actions (T32).
- O nome do módulo Go, dos bindings, do `name` em `frontend/package.json`, do repositório e da pasta do projeto.
- Os outros arquivos de macOS (`build/darwin/**`, exceto o `icons.icns`, e `build/appicon.icon`) e o empacotamento Linux (`build/linux/**`), que o projeto não usa. Com o `APP_NAME` novo, o `nfpm.yaml` continua com o nome antigo.
- `build/windows/nsis/**` e `build/windows/msix/**`.
- Continuar lendo `APONTADOR_DB` por compatibilidade.
- Cores, textos e layout das telas, exceto o nome e o logo do cabeçalho.
- `CLAUDE.md` e `docs/estrutura.md`, que citam o nome antigo. Só mudam com ordem do usuário.

## Registro
- 2026-12-21 15:11 — iniciada (fase vermelho)
- 2026-12-21 15:13 — vermelho confirmado: 5 teste(s) obrigatório(s) falhando
- 2026-12-21 15:20 — verificação automática ok; aguardando validação manual do usuário
- 2026-12-21 15:57 — concluída (validação manual aprovada pelo usuário); verificação completa ok
