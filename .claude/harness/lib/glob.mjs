// Conversão mínima de glob para RegExp, sem dependências.
// Suporta: `**` (qualquer coisa, inclusive `/`), `**/` (zero ou mais diretórios),
// `*` (qualquer coisa exceto `/`), `?` (um caractere exceto `/`) e `{a,b}` (alternativas literais).

const ESPECIAIS = /[.+^$()|[\]\\]/g;

function escapar(texto) {
  return texto.replace(ESPECIAIS, '\\$&');
}

export function globParaRegex(glob) {
  let re = '';
  let i = 0;
  while (i < glob.length) {
    const c = glob[i];
    if (c === '*') {
      if (glob[i + 1] === '*') {
        if (glob[i + 2] === '/') {
          re += '(?:.*/)?';
          i += 3;
        } else {
          re += '.*';
          i += 2;
        }
        continue;
      }
      re += '[^/]*';
      i += 1;
      continue;
    }
    if (c === '?') {
      re += '[^/]';
      i += 1;
      continue;
    }
    if (c === '{') {
      const fim = glob.indexOf('}', i);
      if (fim > i) {
        const alternativas = glob.slice(i + 1, fim).split(',').map(escapar);
        re += '(?:' + alternativas.join('|') + ')';
        i = fim + 1;
        continue;
      }
    }
    re += escapar(c);
    i += 1;
  }
  return new RegExp('^' + re + '$');
}

const cache = new Map();

export function casaGlob(caminho, glob) {
  let re = cache.get(glob);
  if (!re) {
    re = globParaRegex(glob);
    cache.set(glob, re);
  }
  return re.test(caminho);
}

export function casaAlgum(caminho, globs) {
  return globs.some((g) => casaGlob(caminho, g));
}
