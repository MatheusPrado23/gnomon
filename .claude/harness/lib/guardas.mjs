// Decisões puras dos hooks de guarda (testáveis sem Claude Code).
import { casaAlgum } from './glob.mjs';
import { CLI_TAREFA, ehArquivoDeTeste } from './projeto.mjs';
import { parseTarefa } from './tarefas.mjs';

const permitir = () => ({ permitido: true, motivo: '' });
const negar = (motivo) => ({ permitido: false, motivo });

// ---------------------------------------------------------------- edição

// Mesmo critério de listarTarefas: Tnn-*.md direto em docs/tarefas.
export function ehArquivoDeTarefa(rel) {
  return /^docs\/tarefas\/T\d{2}-[^/]*\.md$/.test(rel ?? '');
}

// Conteúdo do arquivo depois da edição, para validar antes de aplicar.
// null: a própria ferramenta vai recusar (texto não encontrado ou ambíguo) ou não é edição de texto.
export function conteudoAposEdicao(antes, ferramenta, entrada = {}) {
  if (ferramenta === 'Write') return typeof entrada.content === 'string' ? entrada.content : null;
  if (ferramenta === 'Edit') return substituir(antes, entrada.old_string, entrada.new_string, entrada.replace_all);
  if (ferramenta === 'MultiEdit') {
    let texto = antes;
    for (const e of entrada.edits ?? []) {
      texto = substituir(texto, e.old_string, e.new_string, e.replace_all);
      if (texto === null) return null;
    }
    return texto;
  }
  return null;
}

function substituir(texto, velho, novo = '', todas = false) {
  if (typeof velho !== 'string') return null;
  if (velho === '') return texto === null || texto === undefined ? novo : null; // Edit com old_string vazio cria o arquivo
  if (typeof texto !== 'string') return null;
  const partes = texto.split(velho); // split/join: sem os padrões especiais ($&, $1) de String.replace
  if (partes.length === 1 || (partes.length > 2 && !todas)) return null;
  return partes.join(novo);
}

function registroDe(tarefa) {
  return (tarefa.secoes['registro'] ?? []).map((l) => l.trimEnd()).filter(Boolean);
}

// Tarefa editada pelo Claude (com ordem do usuário): formato válido; Status e Registro são do CLI.
function decidirTarefa({ rel, antes, depois }) {
  if (depois === null || depois === undefined) return permitir(); // a ferramenta vai recusar sozinha
  const nova = parseTarefa(depois, rel);
  const velha = typeof antes === 'string' ? parseTarefa(antes, rel) : null;
  const errosNovos = nova.erros.filter((e) => !(velha?.erros ?? []).includes(e));
  const secoes = Object.keys(nova.secoes);
  if (secoes.length && secoes.at(-1) !== 'registro') errosNovos.push('"## Registro" precisa ser a última seção');
  if (errosNovos.length) {
    return negar(
      `"${rel}" ficaria fora do formato de docs/tarefas/README.md:\n` + errosNovos.map((e) => `  - ${e}`).join('\n'),
    );
  }
  if (velha === null) {
    if (nova.status !== 'pendente') {
      return negar(`Tarefa nova nasce com "- **Status:** pendente". Quem muda o status é o CLI (\`${CLI_TAREFA}\`).`);
    }
    if (registroDe(nova).length) return negar('Tarefa nova nasce com "## Registro" vazio. Quem escreve nele é o CLI.');
    return permitir();
  }
  if (nova.status !== velha.status) {
    return negar(
      `O status de ${velha.id ?? rel} ("${velha.status}") só muda pelo CLI (\`${CLI_TAREFA}\`), ` +
        'nem com ordem do usuário. Para voltar uma tarefa concluída, o usuário roda `reabrir`.',
    );
  }
  if (registroDe(nova).join('\n') !== registroDe(velha).join('\n')) {
    return negar(`O "## Registro" de ${velha.id ?? rel} é escrito só pelo CLI. Deixe as linhas existentes como estão.`);
  }
  return permitir();
}

// antes/depois só importam para arquivos de tarefa: o hook lê o arquivo e simula a edição.
export function decidirEdicao({ rel, estrutura, ativas, antes = null, depois = null }) {
  if (rel === null || rel === undefined) return permitir(); // fora do projeto (memória, scratchpad)

  if (casaAlgum(rel, estrutura.protegidos)) {
    return negar(
      `"${rel}" é protegido e só o usuário pode editar (harness ou arquivo gerado). ` +
        'Se a mudança for necessária, pare e peça ao usuário.',
    );
  }
  if (casaAlgum(rel, estrutura.ignorar)) {
    return negar(`"${rel}" está em um diretório gerado/ignorado e não deve ser editado à mão.`);
  }
  if (!casaAlgum(rel, estrutura.permitidos)) {
    return negar(
      `"${rel}" está fora da estrutura travada (docs/estrutura.md). ` +
        'Não crie pacotes, diretórios ou arquivos novos fora dela; peça ao usuário se achar necessário.',
    );
  }
  // Documentos não dependem de tarefa ativa. A ordem explícita do usuário é regra do CLAUDE.md §3.1:
  // o hook não vê a conversa, então aqui só garante o formato das tarefas.
  if (casaAlgum(rel, estrutura.documentos ?? [])) {
    return ehArquivoDeTarefa(rel) ? decidirTarefa({ rel, antes, depois }) : permitir();
  }
  if (ativas.length === 0) {
    return negar(`Nenhuma tarefa ativa. Peça ao usuário para iniciar uma (\`${CLI_TAREFA} iniciar\`).`);
  }
  if (ativas.length > 1) {
    return negar(`Há mais de uma tarefa ativa (${ativas.map((t) => t.id).join(', ')}). Peça ao usuário para corrigir docs/tarefas.`);
  }
  const ativa = ativas[0];
  if (!casaAlgum(rel, ativa.arquivos)) {
    return negar(
      `"${rel}" não está em "Arquivos permitidos" da ${ativa.id}. Permitidos:\n` +
        ativa.arquivos.map((a) => `  - ${a}`).join('\n') +
        '\nSe precisar de outro arquivo, pare e peça ao usuário. Com a ordem dele, você ajusta a tarefa.',
    );
  }
  if (ativa.tdd && ativa.status === 'vermelho' && !ehArquivoDeTeste(rel)) {
    return negar(
      `${ativa.id} está na fase VERMELHO: escreva primeiro os testes obrigatórios (só arquivos *_test.go / *.test.ts[x]). ` +
        `Quando todos existirem e falharem, rode \`${CLI_TAREFA} vermelho\` para liberar a implementação.`,
    );
  }
  return permitir();
}

// ---------------------------------------------------------------- bash

const COMANDOS_DE_ARQUIVO = new Set([
  'rm', 'rmdir', 'mv', 'cp', 'mkdir', 'touch', 'ln', 'chmod', 'chown', 'truncate',
  'dd', 'install', 'unlink', 'rsync', 'tee', 'patch', 'shred',
]);
const EMBRULHOS = new Set(['sudo', 'command', 'exec', 'env', 'time', 'nohup', 'xargs', 'nice']);
const NPX_PERMITIDOS = new Set(['vitest', 'tsc', 'vite']);
const ALVOS_LIVRES = /^(\/dev\/(null|stdout|stderr)|nul|NUL|\/tmp\/.*)$/;

function semAspas(cmd) {
  return cmd.replace(/'[^']*'/g, "''").replace(/"(?:[^"\\]|\\.)*"/g, '""');
}

function segmentos(cmdLimpo) {
  return cmdLimpo
    .split(/&&|\|\||;|\||\n|\$\(|`|\(|\)/)
    .map((s) => s.trim())
    .filter(Boolean);
}

function tokensDoComando(segmento) {
  const tokens = segmento.split(/\s+/).filter(Boolean);
  let i = 0;
  while (i < tokens.length) {
    const t = tokens[i];
    if (/^[A-Za-z_][A-Za-z0-9_]*=/.test(t)) { i += 1; continue; }
    if (EMBRULHOS.has(t.split('/').pop())) {
      i += 1;
      while (i < tokens.length && tokens[i].startsWith('-')) i += 1;
      continue;
    }
    break;
  }
  return tokens.slice(i);
}

function nomePacoteNpm(arg) {
  if (arg.startsWith('@')) {
    const segundo = arg.indexOf('@', 1);
    return segundo > 0 ? arg.slice(0, segundo) : arg;
  }
  return arg.split('@')[0];
}

function argumentosNpm(tokens) {
  // devolve { sub, args } pulando flags globais como --prefix <dir>
  let i = 1;
  let sub = null;
  const args = [];
  while (i < tokens.length) {
    const t = tokens[i];
    if (t === '--prefix' || t === '-C' || t === '--workspace' || t === '-w') { i += 2; continue; }
    if (t.startsWith('-')) { i += 1; continue; }
    if (sub === null) sub = t;
    else args.push(t);
    i += 1;
  }
  return { sub, args };
}

export function decidirBash({ comando, estrutura, ativas }) {
  const bruto = String(comando ?? '');
  const limpo = semAspas(bruto);
  const ativa = ativas.length === 1 ? ativas[0] : null;
  const liberado = Boolean(ativa?.shellLiberado);

  // 1. Exclusivo do usuário (vale sempre).
  if (/--aprovado-por-humano\b/.test(bruto)) {
    return negar('A flag --aprovado-por-humano é exclusiva do usuário. Peça para ele rodar o comando.');
  }
  if (/tarefa\.mjs\s+reabrir\b/.test(bruto)) {
    return negar('Reabrir tarefa é decisão do usuário. Peça para ele rodar o comando.');
  }

  // 2. Git destrutivo / publicação (vale sempre).
  if (/\bgit\s+(push|clean|restore|stash|rebase|filter-branch|reset\s+--hard|checkout\s+--)/.test(limpo)) {
    return negar('Comando git destrutivo ou de publicação bloqueado pelo harness. Peça ao usuário.');
  }

  // 3. Script inline que escreve arquivos.
  if (
    !liberado &&
    /\b(node|python3?)\b[^|;&]*\s(-e|--eval|-c)\s/.test(bruto) &&
    /(writeFile|appendFile|rmSync|rmdirSync|unlink|mkdir|rename|copyFile|createWriteStream|open\([^)]*['"][wa])/.test(bruto)
  ) {
    return negar('Escrever arquivos com script inline contorna as guardas. Use as ferramentas Write/Edit.');
  }

  for (const seg of segmentos(limpo)) {
    const tokens = tokensDoComando(seg);
    if (tokens.length === 0) continue;
    const cmd = tokens[0].split('/').pop();

    // 4. Dependências.
    if (cmd === 'go' && tokens[1] === 'install') {
      return negar('`go install` instala ferramentas globais: peça ao usuário (pré-requisitos ficam com ele).');
    }
    if (cmd === 'go' && tokens[1] === 'get') {
      const mods = tokens.slice(2).filter((t) => !t.startsWith('-')).map((t) => t.split('@')[0]);
      const fora = mods.filter(
        (m) => !estrutura.dependencias.go.some((p) => m === p || m.startsWith(`${p}/`)),
      );
      if (fora.length) {
        return negar(`Dependência Go fora da lista permitida: ${fora.join(', ')}. Nova dependência exige decisão do usuário (ADR).`);
      }
    }
    if (cmd === 'pnpm' || cmd === 'yarn' || cmd === 'bun') {
      return negar('Use npm (o lockfile do projeto é package-lock.json).');
    }
    if (cmd === 'npm') {
      const { sub, args } = argumentosNpm(tokens);
      if (['install', 'i', 'add', 'isntall', 'in'].includes(sub) && args.length) {
        const fora = args.map(nomePacoteNpm).filter((p) => !estrutura.dependencias.npm.includes(p));
        if (fora.length) {
          return negar(`Pacote npm fora da lista permitida: ${fora.join(', ')}. Nova dependência exige decisão do usuário (ADR).`);
        }
      }
    }
    if (cmd === 'npx') {
      const alvo = tokens.slice(1).find((t) => !t.startsWith('-'));
      if (!alvo || !NPX_PERMITIDOS.has(alvo)) {
        return negar(`npx só para binários locais (${[...NPX_PERMITIDOS].join(', ')}). Use os scripts do package.json.`);
      }
    }

    if (liberado) continue;

    // 5. Comandos que mexem em arquivos.
    if (COMANDOS_DE_ARQUIVO.has(cmd)) {
      return negar(
        `\`${cmd}\` altera arquivos por fora das guardas. Use Write/Edit nos arquivos permitidos da tarefa ` +
          '(a tarefa precisa de "Shell de arquivos: liberado" para isso).',
      );
    }
    if (cmd === 'sed' && tokens.some((t) => t === '--in-place' || /^-[a-zA-Z]*i/.test(t))) {
      return negar('`sed -i` altera arquivos por fora das guardas. Use a ferramenta Edit.');
    }
    if (cmd === 'perl' && tokens.some((t) => /^-[a-zA-Z]*i/.test(t))) {
      return negar('`perl -i` altera arquivos por fora das guardas. Use a ferramenta Edit.');
    }
    if (cmd === 'find' && tokens.some((t) => t === '-delete' || t === '-exec' || t === '-execdir')) {
      return negar('`find -delete/-exec` bloqueado pelo harness.');
    }
  }

  // 6. Redirecionamento para arquivo.
  if (!liberado) {
    const re = /(?:&|\d)?>>?(?!&|\()\s*([^\s;&|()<>]+)/g;
    let m;
    while ((m = re.exec(limpo)) !== null) {
      if (!ALVOS_LIVRES.test(m[1])) {
        return negar(`Redirecionamento para arquivo ("${m[0].trim()}") bloqueado. Use Write/Edit, ou redirecione para /dev/null ou /tmp.`);
      }
    }
  }

  return permitir();
}
