# T30 — Metadados com o nome do app e MSI de teste

- **Status:** concluida
- **Depende de:** T29
- **TDD:** não
- **Validação manual:** sim
- **Shell de arquivos:** liberado

## Objetivo

Trocar a empresa nos metadados do executável para o nome do app (`Apontador`). Depois, gerar fora do repositório um `.exe` oficial e um MSI de teste, para saber se o antivírus dessas máquinas deixa o app rodar quando ele é instalado por MSI.

## Contexto

- Em algumas máquinas, o antivírus pôs em quarentena o `apontador.exe` gerado pelo `wails3 build` (18/12/2026). A detecção foi heurística, pelo conteúdo do arquivo, e não pelo jeito como ele chegou à máquina.
- O projeto duplicata (Rust) distribui um MSI feito com WiX que passa nessas máquinas: instala por usuário em `%LocalAppData%\Programs` e não é assinado. Como a detecção é pelo conteúdo, o MSI provavelmente não resolve sozinho. Este teste confirma isso antes de montar o instalador definitivo, que é outra tarefa.
- `build/config.yml` é a fonte dos metadados, e `build/windows/info.json` vira o recurso de versão do `.exe` (T21). O MSI de teste usa `Apontador` como fabricante, assim como o duplicata usa o nome do próprio app.
- O Go só embute o recurso de ícone e versão (`.syso`) que está na pasta do pacote, e lê o arquivo direto do disco. Por isso o build cria `wails_windows_amd64.syso` na raiz por alguns segundos e apaga em seguida. O shell de arquivos fica liberado só para isso.

## Especificação

1. **Metadados:** `companyName` em `build/config.yml` e `CompanyName` em `build/windows/info.json` passam de `Prado` para `Apontador`. O copyright (`© 2026, Prado`), o nome do produto, a descrição, o identificador e a versão (`0.1.0`) não mudam.
2. **Executável oficial de teste**, gerado no WSL sem o `wails3 build` completo. O build completo roda `go mod tidy` e regenera bindings e ícones, que ficam fora desta tarefa. Os passos:
   - `npm --prefix frontend run build`;
   - `wails3 generate syso` com `build/windows/icon.ico`, `build/windows/wails.exe.manifest` e `build/windows/info.json`, gravando `wails_windows_amd64.syso` na raiz;
   - `go build` com as flags de produção da task `windows:build` (`-tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui"`, com `GOOS=windows GOARCH=amd64 CGO_ENABLED=0`), gravando fora do repositório;
   - apagar o `.syso` logo depois.
3. **MSI de teste** gerado com o `wixl` (msitools), a partir de um `.wxs` no scratchpad, fora do repositório. Ele tem:
   - fabricante `Apontador`;
   - instalação por usuário em `%LocalAppData%\Programs\Apontador`, sem pedir administrador;
   - atalho no Menu Iniciar;
   - o `.exe` dentro do próprio `.msi`;
   - atualização por cima, sem permitir versão mais antiga;
   - um `UpgradeCode` só de teste.

   Vão para a pasta Downloads do usuário o `apontador-0.1.0-teste.msi` e o `.exe` avulso do mesmo build (`apontador-0.1.0-teste.exe`), que serve de teste de controle.

## Arquivos permitidos

- `build/config.yml`
- `build/windows/info.json`

## Testes obrigatórios

Nenhum: a tarefa só muda metadados e gera artefatos de teste fora do repositório. A verificação completa precisa passar.

## Critérios de aceite

Automáticos:
- [ ] `node .claude/harness/tarefa.mjs concluir` passa a verificação completa.
- [ ] Depois do build, o `git status` mostra alterados só `build/config.yml` e `build/windows/info.json`, e não sobra `.syso` na raiz.
- [ ] As tabelas do MSI mostram que ele não pede elevação, instala em `%LocalAppData%\Programs\Apontador` e cria o atalho no Menu Iniciar.
- [ ] O recurso de versão do `.exe` de teste mostra a empresa `Apontador`.

Manuais (o usuário, numa máquina onde o antivírus bloqueou o `.exe`):
- [ ] O MSI instala sem pedir administrador, e "Aplicativos instalados" mostra o Apontador com editor `Apontador` e o ícone do app.
- [ ] O atalho do Menu Iniciar abre o app, ou o antivírus bloqueia. O resultado vai para o relato, seja qual for: a tarefa serve para obter essa informação.
- [ ] Opcional, se o MSI passar: rodar o `.exe` avulso do mesmo build mostra se foi o MSI que evitou o bloqueio.
- [ ] O MSI de teste é desinstalado depois.

O usuário confirma com `node .claude/harness/tarefa.mjs concluir --aprovado-por-humano`.

## Fora de escopo

- O instalador definitivo: `.wxs` no repositório, WiX v7, task no Taskfile, workflow do GitHub Actions, checagem do WebView2 e abrir o app ao fim da instalação. Fica para outra tarefa, conforme o resultado deste teste.
- O copyright, o nome do binário, `main.go`, código de produção, ícones, `build/windows/nsis/**` e `build/windows/msix/**`.
- Assinatura de código.

## Registro
- 2026-12-21 09:57 — iniciada (fase verde)
- 2026-12-21 10:00 — verificação automática ok; aguardando validação manual do usuário
- 2026-12-21 10:41 — concluída (validação manual aprovada pelo usuário); verificação completa ok
