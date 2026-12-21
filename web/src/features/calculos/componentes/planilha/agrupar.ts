import type { CampoDoCalculo } from "../../api/planilha";

/*
 * Pena em anos, meses e dias (spec 094, criminal.md §1.1): o catálogo manda três inteiros
 * (penaAnos, penaMeses, penaDias); a tela junta os que vêm em sequência numa linha só.
 */
export type Peca =
  | { tipo: "campo"; campo: CampoDoCalculo }
  | { tipo: "pena"; campos: CampoDoCalculo[] };

const PARTES = ["anos", "meses", "dias"] as const;

function parteDa(campo: CampoDoCalculo): { prefixo: string; parte: number } | null {
  if (campo.tipo !== "inteiro") return null;
  const m = /^(.*?)_?(anos|meses|dias)$/i.exec(campo.chave);
  if (m === null) return null;
  const parte = PARTES.findIndex((p) => p === m[2]?.toLowerCase());
  return { prefixo: (m[1] ?? "").toLowerCase(), parte };
}

// quantos campos a partir de i formam a pena (anos, meses e, se houver, dias, nessa ordem)
function tamanhoDaPena(campos: CampoDoCalculo[], i: number): number {
  const primeiro = campos[i];
  const base = primeiro === undefined ? null : parteDa(primeiro);
  if (base === null || base.parte !== 0) return 1;
  let n = 1;
  for (; n < PARTES.length; n++) {
    const prox = campos[i + n];
    const p = prox === undefined ? null : parteDa(prox);
    if (p === null || p.prefixo !== base.prefixo || p.parte !== n) break;
  }
  return n >= 2 ? n : 1;
}

export function agruparCampos(campos: CampoDoCalculo[]): Peca[] {
  const pecas: Peca[] = [];
  for (let i = 0; i < campos.length;) {
    const n = tamanhoDaPena(campos, i);
    const atual = campos.slice(i, i + n);
    const [primeiro] = atual;
    if (n > 1) pecas.push({ tipo: "pena", campos: atual });
    else if (primeiro !== undefined) pecas.push({ tipo: "campo", campo: primeiro });
    i += n;
  }
  return pecas;
}

export function chaveDaPeca(p: Peca): string {
  return p.tipo === "campo" ? p.campo.chave : p.campos.map((c) => c.chave).join("-");
}
