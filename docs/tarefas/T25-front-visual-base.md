# T25 — frontend: tema visual, cabeçalho, abas e aviso de inatividade

- **Status:** concluida
- **Depende de:** T21
- **TDD:** sim
- **Validação manual:** não
- **Shell de arquivos:** bloqueado

## Objetivo

Trazer a base do layout novo para o app: os tokens de cor e tipografia, o cartão do app, o cabeçalho com logo, as abas segmentadas, os ícones e o aviso de inatividade no mesmo padrão. As telas Timer e Resumo ganham o visual completo nas T26 a T28.

## Contexto

- Referência visual: `docs/.tmp/apontador.html`, enquanto existir. Tudo o que a série T25 a T28 precisa dele está transcrito nesta tarefa e nas seguintes, porque a pasta `docs/.tmp/` é apagada ao fim da série (T28).
- O mockup é uma base. As funcionalidades atuais continuam todas: onde o mockup diverge delas (ex.: "Em andamento" em vez de "Rodando", "Iniciar" bloqueado com timer ativo, só 3 períodos), vale o comportamento atual, com o visual do mockup.
- `docs/arquitetura.md` §9. A janela do app tem 420×640 (`main.go`).

## Especificação

**Tokens** (`styles.css`, como variáveis CSS em `:root`):

| Uso | Valor |
|---|---|
| Fonte | `Inter, 'Segoe UI', system-ui, sans-serif`, base 14px. Não adicione arquivos de fonte (no Windows cai em Segoe UI). |
| Texto / fundo da página / superfície | `#20353b` / `#edf2f1` / `#ffffff` |
| Texto secundário | `#62767b` |
| Destaque (botão primário, logo, links) | `#087d73`; texto da aba ativa `#126d63` |
| Linhas e contornos | divisórias `#dce5e4`; contorno do app `#d4dfdd`; campo `#cbdad8` com fundo `#fbfdfc` |
| Fundo das abas | `#edf3f2`; aba inativa com texto `#51696d` |
| Realce claro (caixa de total, pílula de total do dia) | fundo `#e7f3ef`, borda `#c9e4dd`, número `#135a50` |
| Caixa do ícone de linha | fundo `#e4f2ef`, ícone `#087d73` |
| Foco | `outline: 3px solid #56c4b6; outline-offset: 3px` em `:focus-visible` |
| Aviso (novo, fora do mockup) | fundo `#fff6e3`, borda `#f0d9a8`, texto `#5c4512`, ícone `#a86b00` |
| Erro (novo, fora do mockup) | fundo `#fdeeee`, borda `#f2c9c9`, texto `#8f2424` |

Raios: app 22px; abas 12px (trilho) e 9px (aba); campos e botões 10px; cartão do timer 18px; listas 14px; caixa de total 15px; caixa de ícone 10px; pílulas 20px. Sombra do app `0 18px 50px #234b4914` e da aba ativa `0 1px 4px #244c4920`.

**Layout**
- `.app`: cartão branco `width: min(100% - 32px, 560px)`, `margin: 40px auto`, contorno, raio 22 e sombra. Cabeçalho `24px 26px 18px`, abas com `margin: 0 26px` e conteúdo com `22px 26px 26px`.
- `@media (max-width: 420px)`, que é o caso da janela do app: o cartão ocupa a janela inteira (sem margem, contorno, raio nem sombra, `min-height: 100vh`). Cabeçalho `19px 16px 15px`, abas `margin: 0 16px`, conteúdo `18px 16px`.
- O conteúdo rola verticalmente quando não cabe em 640 px de altura. Sem rolagem horizontal em 420 px.
- Transições (`background`, `transform` .15s e `translateY(1px)` no `:active`) só dentro de `@media (prefers-reduced-motion: no-preference)`.
- Botão primário (`.primary`): fundo `#087d73`, texto branco, raio 10, `padding: 11px 17px`, peso 650, `opacity: .5` quando desabilitado. Botão de link (`.link`): sem borda nem fundo, texto `#087d73`, peso 650.
- Os estilos atuais de `TimerPanel` e `SummaryView` continuam funcionando, adaptados aos tokens, até as T26 e T28 os substituírem.

**`components/Icons.tsx`**: ícones SVG em linha, como componentes, com `aria-hidden="true"`, `focusable="false"`, `stroke="currentColor"` e sem `<title>`. Tamanho por prop, com padrão próprio de cada ícone. Para esta tarefa: `LogoIcon` (relógio do logo do mockup) e `PauseCircleIcon` (aviso). As tarefas seguintes acrescentam os seus.

**`App.tsx`**
- Cabeçalho: caixa do logo (43×43, fundo `#087d73`, raio 13, ícone branco 27px), `<h1>` "Apontador" (23px, peso 720, `letter-spacing: -0.9px`) e abaixo "Controle de tempo" (12px, texto secundário).
- Abas: trilho `role="tablist"` (fundo `#edf3f2`, raio 12, `padding: 4px`, `gap: 4px`) com as abas **Timer** e **Resumo** dividindo a largura. A aba ativa fica com fundo branco, texto `#126d63` e sombra. Mantém `role="tab"`, `aria-selected`, `aria-controls` e o `tabpanel` com `aria-labelledby`.
- `IdleBanner` fica no topo do conteúdo, acima do painel da aba, visível nas duas abas.

**`IdleBanner.tsx`** (só markup e classes; o comportamento não muda): caixa no padrão "aviso" (raio 14, `padding: 14px`), com o ícone `PauseCircleIcon` em caixa de 34×34, o texto atual da mensagem e as ações **Retomar** (`.primary`) e **Dispensar** (`.link`). Continua `role="status"`.

Restrições de acessibilidade, que os testes existentes dependem delas:
- ícones nunca entram no nome acessível dos botões. Os nomes continuam exatamente "Iniciar", "Pausar", "Retomar", "Finalizar", "Confirmar", "Cancelar", "Dispensar", "Atualizar" e "Aplicar";
- só o `IdleBanner` usa `role="status"`. Avisos ao vivo de outros componentes usam `aria-live="polite"` sem `role`.

## Arquivos permitidos

- `frontend/src/styles.css`
- `frontend/src/App.tsx`
- `frontend/src/App.test.tsx`
- `frontend/src/components/Icons.tsx`
- `frontend/src/components/Icons.test.tsx`
- `frontend/src/components/IdleBanner.tsx`
- `frontend/src/components/IdleBanner.test.tsx`

## Testes obrigatórios

- [ts] `frontend/src/App.test.tsx` `exibe a marca com o subtítulo Controle de tempo` — `heading` "Apontador" e o texto "Controle de tempo"
- [ts] `frontend/src/components/Icons.test.tsx` `os ícones são decorativos e não mudam o nome acessível` — `<button><LogoIcon /> Pausar</button>` tem nome "Pausar"; todo ícone exportado renderiza `svg` com `aria-hidden="true"`
- [ts] `frontend/src/components/IdleBanner.test.tsx` `Retomar é a ação principal do aviso` — o botão "Retomar" do aviso tem a classe `primary` e "Dispensar" tem `link`

## Critérios de aceite

- [ ] Todos os testes existentes continuam passando sem mudar nome nem intenção, em especial `exibe o título Apontador`, `alterna entre Timer e Resumo` e os do `IdleBanner`.
- [ ] Nenhuma dependência nova; nada de CSS-in-JS. Os estilos ficam em `styles.css`.
- [ ] `npm --prefix frontend run build` passa.

## Fora de escopo

- Formulário e cartão do timer (T26), últimos apontamentos (T27), Resumo (T28).
- Tema escuro, ícone do executável e da bandeja, tamanho da janela em `main.go`.

## Registro
- 2026-12-19 11:50 — iniciada (fase vermelho)
- 2026-12-19 11:50 — vermelho confirmado: 3 teste(s) obrigatório(s) falhando
- 2026-12-19 11:52 — concluída; verificação completa ok
