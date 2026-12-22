# Gnomon

App desktop Windows para cronometrar o tempo gasto em cards do Jira (Go + Wails v3 + React/TypeScript + SQLite local). Não faz nenhuma conexão de rede: os dados ficam só no seu computador.

## O que o app faz

- **Card do Jira:** você digita o código no formato `PROJ-123`. Letras minúsculas viram maiúsculas, e um código inválido desabilita o botão Iniciar.
- **Timer:** iniciar, pausar, retomar e finalizar. Só existe um timer por vez. Iniciar outro card finaliza o atual, depois de pedir confirmação. Iniciar de novo um card pausado retoma o mesmo timer.
- **Inatividade:** depois de 5 minutos sem teclado e mouse, o timer pausa sozinho, o tempo ocioso não é contado e aparece um aviso com o horário e os minutos descontados. Suspender o Windows também pausa.
- **Fechar e quedas:** ao sair, o timer fica pausado. Se o app for encerrado de forma inesperada, ao abrir de novo o timer volta pausado, com no máximo uns 30 s de diferença.
- **Resumo:** tempo por card em Hoje, Semana, Mês, Tudo ou num período personalizado. Um timer que passa da meia-noite é dividido entre os dois dias.
- **Bandeja do sistema:** o ícone mostra o card e o tempo. O menu tem Pausar/Retomar, Finalizar, Abrir janela e Sair. Fechar a janela no **X** só a esconde e o timer continua. Para encerrar o app, use **Sair** na bandeja.

## Instalar

Baixe a versão mais nova em [Releases](https://github.com/MatheusPrado23/gnomon/releases). Cada versão traz dois arquivos com o mesmo app:

| Arquivo | Quando usar |
|---|---|
| `gnomon-X.Y.Z.msi` | Recomendado. Instala só para o seu usuário, sem pedir administrador, em `%LocalAppData%\Programs\Gnomon`. Cria o atalho no Menu Iniciar e abre o app no fim. Use este se o antivírus bloquear o `.exe`. |
| `gnomon-X.Y.Z.exe` | Roda direto, sem instalar. |

- **Requisito:** Windows 10 ou 11 com o WebView2 Runtime, que já vem no Windows 11 e no 10 atualizado. O instalador não confere isso: sem o WebView2, o app abre sem janela.
- **Atualizar:** rode o MSI da versão nova. Se o app estiver aberto, ele é fechado e o timer fica pausado. Não dá para instalar uma versão mais antiga por cima de uma mais nova.
- **Desinstalar:** em Configurações → Aplicativos → Aplicativos instalados. Os dados em `%APPDATA%\Gnomon` continuam lá.
- **Use a mesma versão no `.exe` e no MSI.** Uma versão nova pode atualizar o banco, e aí uma mais antiga se recusa a abri-lo.
- **Os arquivos não são assinados,** então o Windows pode avisar na primeira execução. Para conferir que vieram deste repositório, rode `gh attestation verify gnomon-X.Y.Z.msi --repo MatheusPrado23/gnomon` ou compare o SHA-256 com o `SHA256SUMS.txt`.
- **Quem usava o Apontador:** o MSI do Gnomon substitui o MSI de teste "Apontador", e os dados migram sozinhos (veja [Onde ficam os dados](#onde-ficam-os-dados)). Se você instalou o "Gnomon (teste)", desinstale-o antes.

## Pré-requisitos

| Ferramenta | Versão | Para quê |
|---|---|---|
| Windows 10/11 com WebView2 Runtime | já vem no Windows 11 e no 10 atualizado | rodar o app |
| [Go](https://go.dev/dl/) | 1.26 ou mais nova | backend |
| [Node.js](https://nodejs.org/) + npm | 20.19+ ou 22.12+ (exigência do Vite 8) | frontend |
| `wails3` | v3.1.0, a mesma do `go.mod` | dev e build no Windows |

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 doctor   # confere se o ambiente está completo
```

O `wails3` já traz o executor de tasks (`wails3 task`), então não é preciso instalar o Task separadamente.

Para rodar `wails3 dev` e `wails3 build` no Windows, use uma cópia do repositório numa pasta do próprio Windows, como `C:\dev\apontador`. Rodar a partir de `\\wsl$\...` não funciona bem, porque o npm não aceita caminho UNC como pasta atual.

## Desenvolvimento (Windows)

```powershell
wails3 dev
```

Compila o app em modo de desenvolvimento, sobe o Vite na porta 9245 e abre a janela. Mudanças no frontend aparecem na hora, e mudanças em Go recompilam o app. As dependências do frontend são instaladas automaticamente na primeira vez.

Depois de mudar a API pública de `internal/desktop`, gere de novo os bindings do TypeScript:

```bash
wails3 generate bindings -clean=true -ts -i
```

## Gerar o executável

### Versão final (Windows)

```powershell
wails3 build
```

O resultado é `bin\gnomon.exe`. Ele roda direto, sem instalação. O `wails3 build`, que é o mesmo que `wails3 task windows:build`:

1. roda `go mod tidy`;
2. compila o frontend (`frontend/dist`);
3. gera o ícone do macOS e um recurso do Windows (`.syso`) com ícone, manifest e versão;
4. compila o Go com as flags de produção (`-tags production`, `-H windowsgui`, sem console);
5. apaga o `.syso`.

Ele pode atualizar `go.mod`, `go.sum` e `build/darwin/icons.icns`. Confira o `git status` depois.

O ícone vem de `build/appicon.svg`. O `build/appicon.png` (1024 px) e o `build/windows/icon.ico` são gerados a partir dele, e o `.ico` tem as versões de 16 e 24 px ajustadas à grade de pixels. Por isso o `wails3 build` não gera o `.ico` de novo.

### Versão de teste (a partir do WSL)

Para testar uma mudança no Windows sem sair do WSL, gere o `.exe` direto numa pasta do Windows:

```bash
npm --prefix frontend install   # só na primeira vez
npm --prefix frontend run build
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags production -trimpath -buildvcs=false \
  -ldflags="-w -s -H windowsgui" -o /mnt/c/Users/<usuario>/Downloads/gnomon.exe .
```

- Funciona sem CGO, porque o SQLite é Go puro (ADR-0002).
- **Roda sem instalação:** abra o `.exe` no Windows.
- **Sem ícone na janela e na barra de tarefas:** falta o recurso `.syso` que o `wails3 build` gera, então o Windows mostra o ícone padrão. O ícone da bandeja aparece normalmente, porque vai embutido no código.
- **Feche o app antes de gerar de novo:** o Windows trava o `.exe` em uso, e o app só permite uma instância aberta. Abrir o novo com o antigo rodando só traz a janela antiga para frente.
- **Não suja o git:** `frontend/dist/` e `*.exe` estão no `.gitignore`.

## Publicar uma versão

O GitHub Actions gera as versões numa máquina Linux, a partir de uma tag (`.github/workflows/release.yml`). Não precisa de tarefa nem de mudar a versão nos arquivos: os `0.1.0` de `build/config.yml`, `build/windows/info.json` e do manifesto valem só para os builds locais.

1. Com a `main` atualizada e o CI verde, crie e envie a tag:

   ```bash
   git tag v0.2.0
   git push origin v0.2.0
   ```

   A tag precisa estar no formato `vX.Y.Z`, com X e Y até 255 e Z até 65535, que são os limites da versão de um MSI.
2. O workflow roda a verificação completa e gera o `.exe`, com ícone e versão, e o `.msi`. Depois atesta a procedência dos dois e cria uma Release em **rascunho** com eles e o `SHA256SUMS.txt`. Acompanhe na aba Actions do GitHub.
3. Baixe o MSI do rascunho e teste numa máquina em que o antivírus bloqueava o `.exe`. O antivírus avalia cada build de novo, então uma versão aprovada não garante a próxima.
4. Se tudo estiver certo, publique a Release no GitHub. Se não, apague o rascunho na página de Releases e a tag (`git push origin :refs/tags/v0.2.0` e `git tag -d v0.2.0`), corrija e gere de novo.

O MSI é definido em `build/windows/msi/gnomon.wxs`, que traz no cabeçalho o comando do `wixl` para gerá-lo localmente. O `UpgradeCode` desse arquivo nunca muda, porque é ele que faz cada versão atualizar a anterior. As decisões e os limites do `wixl` estão no [ADR-0011](docs/adr/0011-instalador-msi-wixl-github-actions.md).

## Onde ficam os dados

| O quê | Caminho |
|---|---|
| Banco SQLite | `%APPDATA%\Gnomon\gnomon.db` |
| Log | `gnomon.log`, na mesma pasta do banco |

A variável de ambiente `GNOMON_BD` troca o caminho do banco, e o log vai junto para a pasta dele. Use isso para testar sem mexer nos dados reais:

```powershell
$env:GNOMON_BD = "$env:TEMP\gnomon-teste.db"
& "$env:USERPROFILE\Downloads\gnomon.exe"
```

Para fazer backup, saia do app pela bandeja e copie a pasta inteira. O banco usa WAL, então pode haver arquivos `-wal` e `-shm` junto do `.db`. Versões novas do app atualizam o banco sozinhas, com migrations, na primeira abertura.

**Dados do Apontador:** o app se chamava Apontador. Na primeira abertura, o Gnomon renomeia `%APPDATA%\Apontador` para `%APPDATA%\Gnomon`, e os arquivos `apontador.db` (com o `-wal` e o `-shm`) e `apontador.log` passam a `gnomon.*`. Nada é sobrescrito: se a pasta `Gnomon` já existir, a antiga fica como está. Com um Apontador antigo aberto, a pasta não pode ser renomeada. Nesse caso, o Gnomon só traz a janela do Apontador para frente, e a migração acontece na próxima abertura, com o Apontador fechado. Com `GNOMON_BD` definido, nada é movido.

## Testes e verificação (WSL/Linux)

Nada em `internal/` importa o Wails, então os testes rodam no Linux sem CGO e sem WebView.

```bash
go test ./internal/...                 # testes Go
npm --prefix frontend test             # testes do frontend (Vitest)
npm --prefix frontend run typecheck
node .claude/harness/verificar.mjs     # verificação completa: inclui cobertura e build Windows
```

## Como trabalhar no projeto (harness)

O desenvolvimento segue **tarefas travadas** com **TDD obrigatório**, aplicados por hooks em `.claude/harness/`:

- As regras para o Claude Code estão em [CLAUDE.md](CLAUDE.md).
- O fluxo das tarefas está em [docs/tarefas/README.md](docs/tarefas/README.md). Cada tarefa define os arquivos que podem ser editados, os testes obrigatórios e os critérios de aceite.
- Uma funcionalidade nova começa com uma tarefa nova em `docs/tarefas/`. O Claude só cria ou edita tarefas e documentos (`docs/`, `README.md` e `CLAUDE.md`) quando o usuário manda. O harness (`.claude/`) continua só do usuário.

```bash
node .claude/harness/tarefa.mjs status     # andamento de todas as tarefas
node .claude/harness/tarefa.mjs atual      # tarefa ativa em detalhe
node .claude/harness/tarefa.mjs iniciar TXX
node .claude/harness/tarefa.mjs vermelho   # fecha a fase vermelho (testes existem e falham)
node .claude/harness/tarefa.mjs concluir   # verificação completa e conclusão
```

Só o usuário roda `concluir --aprovado-por-humano`, nas tarefas com validação manual, e `reabrir`.

## Documentação

- Arquitetura e regras de negócio (RN-01 a RN-13): [docs/arquitetura.md](docs/arquitetura.md)
- Decisões (ADRs): [docs/adr/](docs/adr/)
- Estrutura travada e dependências permitidas: [docs/estrutura.md](docs/estrutura.md)

## Licença

MIT. Veja [LICENSE](LICENSE).
