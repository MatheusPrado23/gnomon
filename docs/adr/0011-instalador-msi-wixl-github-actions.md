# ADR-0011 — Instalador MSI pelo `wixl` no GitHub Actions

- **Status:** aceito
- **Data:** 2026-12-21

## Contexto
Em algumas máquinas onde o app é usado, o antivírus põe em quarentena o `.exe` gerado pelo `wails3 build`. A detecção é heurística, feita pelo conteúdo do arquivo, e o veredito muda de um build para outro. O código não é assinado, e não há como pedir uma exceção ao antivírus.

Na T30, um MSI gerado com o `wixl` e instalado por usuário instalou e rodou numa dessas máquinas. O repositório é público, então o GitHub Actions é gratuito e oferece atestado de procedência.

## Decisão
- **Dois arquivos por versão, com o mesmo app:** `gnomon-X.Y.Z.exe`, que roda sem instalar, e `gnomon-X.Y.Z.msi`. Os dois saem sempre na mesma versão, porque um app mais antigo recusa o banco migrado por um mais novo (`storage.ErrSchemaTooNew`).
- **O MSI é gerado pelo `wixl`** (msitools), que lê o esquema do WiX v3 e roda no Linux. A definição está em `build/windows/msi/gnomon.wxs`. O build usa a imagem `ubuntu-26.04` do GitHub Actions, que traz o `wixl` 0.106, a mesma versão do ensaio local.
- **Instalação por usuário** em `%LocalAppData%\Programs\Gnomon`, sem pedir administrador. O MSI cria o atalho no Menu Iniciar e abre o app no fim da instalação.
- **O `UpgradeCode` é fixo para sempre** (`C5A9B5BD-070C-4FD0-8686-758B4B31A81F`), o mesmo do MSI de teste da T30. Cada versão atualiza a anterior por cima, e instalar uma versão mais antiga é bloqueado.
- **A versão vem só da tag `vX.Y.Z`.** O limite é 255.255.65535, o máximo da versão de um MSI. O workflow grava a versão em cópias de `info.json` e do manifesto que existem só no runner. Os `0.1.0` do repositório valem para os builds locais.
- **Release em rascunho:** antes de publicar, o usuário testa o MSI numa máquina em que o antivírus bloqueava o `.exe`.
- **Sem assinatura de código.** A procedência é comprovada pelo atestado (`actions/attest-build-provenance`, conferido com `gh attestation verify`) e pelo `SHA256SUMS.txt`.
- **Permissões mínimas:**
  - a verificação e o build rodam num job só de leitura;
  - só o job que atesta e publica tem permissão de escrita;
  - os workflows usam só ações oficiais do GitHub, fixadas pelo SHA do commit.

### Alternativas descartadas
- **WiX v4 ou mais novo:** só roda no Windows, o que exigiria uma máquina Windows no CI, e as versões recentes trazem um EULA extra (Open Source Maintenance Fee).
- **NSIS, o instalador padrão do Wails:** o instalador também é um `.exe` e fica sujeito à mesma heurística.
- **MSIX:** exige um certificado de assinatura em que a máquina confie.
- **Assinatura de código:** o custo e o processo não se justificam numa ferramenta de uso individual.

## Consequências
- **O MSI não confere o WebView2.** O `wixl` 0.106 não tem condição de instalação nem ação que mostre erro. Sem o WebView2, o app abre sem janela, e o erro vai só para o log.
- **O "Gnomon (teste)" da T31 precisa ser desinstalado à mão.** Uma segunda regra `<Upgrade>` ao lado do `<MajorUpgrade>` corrompe a tabela Upgrade no `wixl`, então o MSI definitivo não consegue remover aquele teste, que usa outro `UpgradeCode`.
- **Cada versão é testada antes de publicar,** porque o veredito do antivírus pode mudar a cada build.
- **Atualizar com o app aberto fecha o app,** e o timer fica pausado com o motivo `shutdown` (ADR-0007).
- **Trocar a imagem do runner pode trocar a versão do `wixl`.** A `ubuntu-24.04`, por exemplo, traz a 0.103, que não foi testada.
