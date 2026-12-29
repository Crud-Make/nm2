// Mede a arquitetura do web/ (skill arquitetura). Só lê os arquivos: não compila, não roda teste, não trava nada.
//
//	node scripts/arquitetura.mjs                 o que passou do limite e piorou desde a origin/main, e as fronteiras (sai com 1)
//	node scripts/arquitetura.mjs chat            os maiores números de uma feature ou pasta
//	node scripts/arquitetura.mjs -base feat/x    compara com outro branch
import { execFileSync, spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, matchesGlob } from "node:path";

const WEB = join(import.meta.dirname, "..");
const OXLINT = JSON.parse(readFileSync(join(WEB, ".oxlintrc.json"), "utf8"));
const FORA_DA_CONTA = /\.(test|d|gerado)\.tsx?$|\/mocks[/.]/;

// Quem tem `regra` tira o limite do .oxlintrc.json; os dois últimos, que o Oxlint não mede, moram aqui.
const METRICAS = [
  {
    nome: "linhas da função",
    codigo: "eslint(max-lines-per-function)",
    regra: "max-lines-per-function",
  },
  { nome: "complexidade", codigo: "eslint(complexity)", regra: "complexity" },
  { nome: "linhas do arquivo", codigo: "eslint(max-lines)", regra: "max-lines" },
  {
    nome: "imports no arquivo",
    codigo: "import(max-dependencies)",
    regra: "import/max-dependencies",
  },
  { nome: "arquivos na pasta", limite: 40 },
  { nome: "useState no arquivo", limite: 5 },
];

function main(args) {
  const i = args.findIndex((a) => /^--?base$/.test(a));
  const [, base] = i < 0 ? ["", "origin/main"] : args.splice(i, 2);
  const temporaria = mkdtempSync(join(tmpdir(), "arquitetura-"));
  try {
    const config = join(temporaria, "sem-limite.json");
    writeFileSync(config, JSON.stringify(OXLINT, semLimite));
    const agora = medir(WEB, config);
    if (args.length > 0) return mostrarPasta(agora.medidas, args[0]);
    extrairPontoDeSaida(base, temporaria);
    return comparar(medir(temporaria, config).medidas, agora);
  } finally {
    rmSync(temporaria, { recursive: true });
  }
}

// Com limite 0 o Oxlint diz o tamanho de tudo; `files` ganha **/ porque a configuração fica fora do web/.
function semLimite(chave, valor) {
  if (chave === "files") return valor.map((g) => `**/${g}`);
  return chave === "max" ? 0 : valor;
}

function comparar(antes, { medidas, avisos }) {
  const lista = pioras(antes, medidas, limiteDe);
  for (const { metrica, nome, era, n, limite } of lista) {
    console.log(`PIOROU ${metrica}: ${nome} tinha ${era}, tem ${n} (limite ${limite})`);
    avisos[`${metrica} ${nome}`]?.forEach((aviso) => console.log(`  ${aviso}`));
  }
  if (lista.length === 0) console.log("ok: nada passou do limite nem piorou");
  const fronteira = spawnSync("pnpm", ["-s", "fronteira"], { cwd: WEB, stdio: "inherit" });
  return lista.length > 0 || fronteira.status !== 0 ? 1 : 0;
}

/** Lista o que está acima do limite e maior que antes; o que já era grande e não cresceu não entra. */
export function pioras(antes, agora, acharLimite) {
  const lista = [];
  for (const [metrica, nomes] of Object.entries(agora)) {
    for (const [nome, n] of Object.entries(nomes).sort(maiorPrimeiro)) {
      if (n <= antes[metrica]?.[nome]) continue;
      const limite = acharLimite(metrica, nome);
      if (n <= limite) continue;
      const era = valorAntes(antes, agora, metrica, nome);
      if (n > era) lista.push({ metrica, nome, era, n, limite });
    }
  }
  return lista;
}

// Acha o número anterior também de quem só mudou de pasta: mesmo nome curto, sumido de onde estava.
function valorAntes(antes, agora, metrica, nome) {
  const numeros = antes[metrica] ?? {};
  const mudouParaCa = (outro) =>
    curto(outro) === curto(nome) &&
    !(outro in agora[metrica]) &&
    !(outro in agora["linhas do arquivo"]);
  return (
    numeros[nome] ??
    Math.max(
      0,
      ...Object.keys(numeros)
        .filter(mudouParaCa)
        .map((outro) => numeros[outro]),
    )
  );
}

// "src/a/b.tsx › Nome" vira "Nome"; função anônima leva o arquivo junto, senão qualquer uma serviria.
const curto = (nome) => nome.replace(/^.*(?:\/| › (?!anônima))/, "");

const maiorPrimeiro = ([, a], [, b]) => b - a;

function limiteDe(metrica, nome) {
  const { regra, limite } = METRICAS.find((m) => m.nome === metrica) ?? { limite: 0 };
  if (!regra) return limite;
  const [arquivo] = nome.split(" › ");
  const valem = OXLINT.overrides.filter((o) => o.files.some((g) => matchesGlob(arquivo, g)));
  return [OXLINT, ...valem].findLast((o) => o.rules[regra]).rules[regra][1].max; // o último override vence
}

function mostrarPasta(medidas, alvo) {
  const nome = alvo.replace(/^web\/|\/$/g, "");
  const pasta = [`src/features/${nome}`, `src/${nome}`, nome].find((p) => existsSync(join(WEB, p)));
  if (!pasta) throw new Error(`não achei a pasta ${alvo} em web/src`);
  for (const { nome: metrica } of METRICAS) {
    console.log(metrica);
    Object.entries(medidas[metrica])
      .filter(([n]) => `${n}/`.startsWith(`${pasta}/`) && !FORA_DA_CONTA.test(n.split(" › ")[0]))
      .sort(maiorPrimeiro)
      .slice(0, 5)
      .forEach(([n, v]) => console.log(`  ${v} (limite ${limiteDe(metrica, n)})  ${n}`));
  }
  return 0;
}

// Copia o web/ do ponto em que o branch saiu da base, sem trocar os arquivos do worktree.
function extrairPontoDeSaida(base, destino) {
  const git = (...args) => execFileSync("git", args, { cwd: WEB, maxBuffer: Infinity });
  const ponto = git("merge-base", "HEAD", base).toString().trim();
  execFileSync("tar", ["-x", "-C", destino], { input: git("archive", ponto) });
}

/** Devolve o número de cada função, arquivo e pasta por métrica, e as mensagens das outras regras do Oxlint. */
function medir(pasta, config) {
  const medidas = Object.fromEntries(METRICAS.map((m) => [m.nome, {}]));
  const avisos = {};
  const diagnosticos = rodarOxlint(pasta, config).map((d) => ({ ...d, n: numeroDe(d) }));
  for (const d of diagnosticos.sort((a, b) => b.n - a.n)) {
    const metrica = METRICAS.find((m) => m.codigo && m.codigo === d.code);
    if (metrica) {
      medidas[metrica.nome][nomeDe(d, medidas[metrica.nome])] = d.n;
      continue;
    }
    const regra = d.code ?? "erro de sintaxe";
    somar((medidas[regra] ??= {}), d.filename);
    (avisos[`${regra} ${d.filename}`] ??= []).push(`linha ${d.labels[0]?.span.line}: ${d.message}`);
  }
  contarArquivos(pasta, medidas);
  return { medidas, avisos };
}

const somar = (conta, nome) => (conta[nome] = (conta[nome] ?? 0) + 1);

function rodarOxlint(pasta, config) {
  const ignorados = OXLINT.ignorePatterns.map((p) => `--ignore-pattern=${p}`);
  const { stdout, stderr, error } = spawnSync(
    join(WEB, "node_modules/.bin/oxlint"),
    ["-c", config, "-f", "json", ...ignorados],
    { cwd: pasta, encoding: "utf8", maxBuffer: Infinity },
  );
  if (!stdout?.startsWith("{")) throw new Error(`o Oxlint não rodou: ${error ?? stderr + stdout}`);
  return JSON.parse(stdout).diagnostics;
}

// "The function `X` has too many lines (53)." e "function `X` has a complexity of 17."
const numeroDe = (d) =>
  Number(/(?:lines \(|dependencies \(|complexity of )(\d+)/.exec(d.message)?.[1] ?? 0);

// Funções de mesmo nome no arquivo ganham a posição, da maior para a menor, para comparar uma a uma.
function nomeDe(d, usados) {
  if (!/function|complexity/.test(d.code)) return d.filename;
  const nome = `${d.filename} › ${/`(.+?)`/.exec(d.message)?.[1] ?? "anônima"}`;
  let livre = nome;
  for (let vez = 2; livre in usados; vez++) livre = `${nome} (${vez})`;
  return livre;
}

function contarArquivos(pasta, medidas) {
  for (const arquivo of Object.keys(medidas["linhas do arquivo"])) {
    if (!/\.tsx?$/.test(arquivo) || FORA_DA_CONTA.test(arquivo)) continue;
    somar(medidas["arquivos na pasta"], dirname(arquivo));
    const texto = readFileSync(join(pasta, arquivo), "utf8");
    const estados = texto.match(/\buseState\s*[<(]/g);
    if (estados) medidas["useState no arquivo"][arquivo] = estados.length;
  }
}

if (import.meta.main) process.exitCode = main(process.argv.slice(2));
