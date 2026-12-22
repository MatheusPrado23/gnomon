# T32 — Instalador MSI definitivo e publicação pelo GitHub Actions

- **Status:** verde
- **Depende de:** T31
- **TDD:** não
- **Validação manual:** sim
- **Shell de arquivos:** liberado

## Objetivo

Gerar o `.exe` e o `.msi` de cada versão no GitHub Actions a partir de uma tag `vX.Y.Z` e publicar os dois numa Release. O MSI segue o formato validado na T30, já com o nome Gnomon (T31).

## Contexto

- Na T30, o MSI instalado por usuário e gerado com o `wixl` funcionou numa máquina cujo antivírus bloqueava o `.exe` avulso. O veredito do antivírus muda de um build para outro. Por isso cada versão sai como rascunho: o usuário testa o MSI numa dessas máquinas antes de publicar.
- A T31 trocou o nome do app para Gnomon: `bin\gnomon.exe`, dados em `%APPDATA%\Gnomon` e migração automática da pasta antiga na primeira abertura. O MSI de teste da T30 se chama Apontador e instala em `%LocalAppData%\Programs\Apontador`. Como o `UpgradeCode` é o mesmo, a atualização remove o Apontador e instala o Gnomon na pasta nova.
- **Ferramenta:** o `wixl` (msitools), numa máquina Linux do GitHub Actions, a mesma da T30. Limites conferidos no `wixl` 0.106:
  - não há condição de instalação, então não dá para checar o WebView2;
  - não há ação que mostre erro;
  - há `RegistrySearch`, `MajorUpgrade` e uma ação que abre o app ao fim da instalação;
  - `InstallScope="perUser"` já dispensa a elevação.
- **O `wails3`:** só é usado para gerar o `.syso`. No Linux, o binário padrão é ligado à WebKitGTK. Com `CGO_ENABLED=0`, o `go list` das dependências de `cmd/wails3` passa, então a primeira opção é instalá-lo sem CGO. Isso precisa ser confirmado. Se falhar, o job instala os pacotes de desenvolvimento do GTK e da WebKit.
- **Repositório público:** os minutos do GitHub Actions são gratuitos, e o atestado de procedência (`actions/attest-build-provenance`) está disponível.
- **A versão vem só da tag.** O workflow grava a versão nas cópias de `build/windows/info.json` e de `build/windows/wails.exe.manifest` que existem só no runner, e também no MSI. Os `0.1.0` do repositório continuam valendo para os builds locais. Assim, publicar uma versão não exige tarefa.
- O usuário liberou `.github/workflows/*.yml` no `.claude/harness/estrutura.json`.

## Especificação

1. **`build/windows/msi/gnomon.wxs`**, no esquema do WiX v3 que o `wixl` lê, feito a partir do `.wxs` de teste da T30:
   - nome e fabricante `Gnomon`. A versão, o caminho do `.exe` e o do ícone chegam por variável (`-D`);
   - `UpgradeCode` `C5A9B5BD-070C-4FD0-8686-758B4B31A81F`, o mesmo do MSI de teste. Ele fica fixo para sempre: quem instalou o MSI de teste recebe a atualização por cima. Os componentes ganham GUIDs novos, porque a pasta e o nome do `.exe` mudaram;
   - instala por usuário em `%LocalAppData%\Programs\Gnomon`, sem elevação, e cria o atalho no Menu Iniciar. O `.exe` vai dentro do `.msi`, e o ícone aparece em "Aplicativos instalados";
   - `MajorUpgrade` sem downgrade, permitindo reinstalar a mesma versão. A mensagem fica em pt-BR. Se o `wixl` não gravar os acentos certos (conferir no Windows), a mensagem sai sem acento;
   - abre o app ao fim da instalação, inclusive numa atualização, mas não na desinstalação. A ação usa `FileKey` e não espera o app terminar;
   - não mexe nos dados do usuário (`%APPDATA%\Gnomon`, nem o `%APPDATA%\Apontador` de quem ainda não migrou), nem na desinstalação.
2. **`.github/workflows/ci.yml`:** a cada push para `main` e em pull requests, roda `node .claude/harness/verificar.mjs` (verificação completa) numa máquina Linux, com permissão só de leitura.
3. **`.github/workflows/release.yml`:** roda numa tag `v*`, numa máquina Linux:
   - valida a tag: `vX.Y.Z`, com X e Y até 255 e Z até 65535, que são os limites da versão de um MSI;
   - roda a mesma verificação completa do `ci.yml`. Se ela não passar, nada é gerado;
   - gera o frontend. Instala o `wails3` na versão do `go.mod` (v3.1.0), grava a versão da tag nas cópias de `info.json` e do manifesto e gera o `.syso`. Compila com as flags de produção (`GOOS=windows`, `GOARCH=amd64`, `CGO_ENABLED=0`, `-tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui"`);
   - monta o `gnomon-X.Y.Z.msi` com o `wixl`, renomeia o `.exe` para `gnomon-X.Y.Z.exe` e gera o `SHA256SUMS.txt`;
   - gera o atestado de procedência do `.msi` e do `.exe`;
   - cria uma Release em **rascunho** com os três arquivos. A nota diz que eles não são assinados, mostra como verificar a procedência (`gh attestation verify`) e indica o MSI para as máquinas em que o antivírus bloqueia o `.exe`;
   - dá permissão de escrita (`contents: write`, `id-token: write`, `attestations: write`) só ao job que publica;
   - usa só ações oficiais do GitHub, com versão fixada. O Go vem do `go.mod`, e o Node usa a mesma versão maior do ambiente local.
4. **Ensaio local** antes do primeiro push: os mesmos passos do workflow no WSL, com o `.exe` e o `.msi` gravados fora do repositório. O `.syso` existe na raiz só durante o build, e o shell de arquivos fica liberado só para isso.
5. **Documentos**, só com ordem do usuário (CLAUDE.md §3.1): ADR-0011 (MSI pelo `wixl` no GitHub Actions), `docs/estrutura.md` (com `.github/workflows/*.yml`) e o `README.md` (seções "Instalar" e "Publicar uma versão").

## Arquivos permitidos

- `build/windows/msi/gnomon.wxs`
- `.github/workflows/ci.yml`
- `.github/workflows/release.yml`
- `README.md`

## Testes obrigatórios

Nenhum: a tarefa trata de empacotamento e CI. A verificação completa precisa passar, e o ensaio local precisa gerar um MSI com as tabelas da especificação.

## Critérios de aceite

Automáticos:
- [ ] `node .claude/harness/tarefa.mjs concluir` passa a verificação completa.
- [ ] No ensaio local, o `wixl` gera o MSI a partir de `build/windows/msi/gnomon.wxs`. As tabelas mostram que ele não pede elevação, instala em `%LocalAppData%\Programs\Gnomon`, cria o atalho, usa o `UpgradeCode` do teste e tem a ação que abre o app.
- [ ] O `.exe` do ensaio traz a versão passada no recurso de versão, e o `git status` não mostra `.syso` nem outro arquivo fora da lista.

Manuais (o usuário, no GitHub e no Windows):
- [ ] O push para `main` roda o `ci.yml` com sucesso.
- [ ] A tag `v0.2.0` roda o `release.yml` com sucesso e cria a Release em rascunho com `gnomon-0.2.0.msi`, `gnomon-0.2.0.exe` e `SHA256SUMS.txt`. O `gh attestation verify` confirma a procedência dos dois arquivos.
- [ ] Instalar a 0.2.0 por cima do MSI de teste (Apontador 0.1.0), com o app aberto e o timer rodando, fecha o app (timer pausado com motivo `shutdown`), conclui a instalação e abre o Gnomon no fim, com os apontamentos antigos. Em "Aplicativos instalados" fica um único Gnomon, na versão 0.2.0, e a pasta `%LocalAppData%\Programs\Apontador` e o atalho antigo somem.
- [ ] O atalho do Menu Iniciar abre o app, e Propriedades → Detalhes do `.exe` mostra a versão 0.2.0.
- [ ] Numa máquina em que o antivírus bloqueava o `.exe`, o MSI instala e o app roda.
- [ ] Desinstalar mantém os dados em `%APPDATA%\Gnomon`.
- [ ] O usuário publica a Release.

O usuário confirma com `node .claude/harness/tarefa.mjs concluir --aprovado-por-humano`.

## Fora de escopo

- Assinatura de código, WiX v7, máquina Windows no GitHub Actions e a checagem do WebView2, que o `wixl` não suporta.
- Outros arquivos em `.github/` além dos workflows, como Dependabot e templates. Precisam de mudança no `estrutura.json` e de decisão do usuário.
- Configurações do repositório no GitHub, que ficam com o usuário.
- Código do app, Taskfiles, `build/windows/nsis/**`, `build/windows/msix/**`, iniciar com o Windows e a versão gravada nos arquivos do repositório.

## Registro
- 2026-12-21 17:51 — iniciada (fase verde)
- 2026-12-21 17:57 — verificação automática ok; aguardando validação manual do usuário
