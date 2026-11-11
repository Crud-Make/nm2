// gera a lista de ferramentas do Turno a partir do registro real do backend (spec 051, cenário 5): lê
// back/internal/agente/ferramentas_permitidas_test.go, que o próprio go test (TestFerramentasDoTurno_SoAsPermitidas)
// mantém igual a ferramentasConhecidas (agente/ferramentas.go:145); ferramenta nova sem rótulo passa a citar o nome
// que falta em vez de sumir numa lista fixa em TypeScript.
import { readFile, writeFile } from "node:fs/promises";

const ORIGEM = new URL(
  "../../back/internal/agente/ferramentas_permitidas_test.go",
  import.meta.url,
);
const DESTINO = new URL("../src/features/agente/ferramentas-do-turno.gerado.ts", import.meta.url);
const MARCA = "var permitidasNoTurno = []string{";

const fonte = await readFile(ORIGEM, "utf8");
const inicio = fonte.indexOf(MARCA);
if (inicio === -1) {
  throw new Error(
    `gera-ferramentas-do-turno: não achei "${MARCA}" em ${ORIGEM.pathname}; o arquivo mudou de forma?`,
  );
}
const fim = fonte.indexOf("}", inicio + MARCA.length);
if (fim === -1) {
  throw new Error("gera-ferramentas-do-turno: não achei o fechamento do array permitidasNoTurno.");
}
const nomes = [...fonte.slice(inicio + MARCA.length, fim).matchAll(/"([a-z0-9_]+)"/g)].map(
  (m) => m[1],
);
if (nomes.length === 0) {
  throw new Error(
    "gera-ferramentas-do-turno: permitidasNoTurno não tem nenhum nome; nada para gerar.",
  );
}

const corpo = nomes.map((nome) => `  "${nome}",`).join("\n");
await writeFile(
  DESTINO,
  `// Gerado por scripts/gera-ferramentas-do-turno.mjs a partir de\n` +
    `// back/internal/agente/ferramentas_permitidas_test.go (permitidasNoTurno). Não editar à mão: rode\n` +
    `// "pnpm gerar:ferramentas" de novo depois de mexer no registro do backend.\n` +
    `export const FERRAMENTAS_DO_TURNO = [\n${corpo}\n] as const;\n`,
);
