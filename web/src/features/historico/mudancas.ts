import {
  DIMENSOES,
  type Dimensao,
  type NomeDaDimensao,
  type RetratoDePermissao,
} from "./api/tipos";
import { ESTADOS_DA_DIMENSAO, NOMES_DAS_AREAS, NOMES_DAS_DIMENSOES } from "./formatacao";

export const ORIGENS = {
  validacao_lote: "Validação em lote",
  revisao_liberar: "Revisão: liberado",
  revisao_manter_restrito: "Revisão: mantido restrito",
} as const;

// a dimensão como texto: estado e, para área e direção, o valor; espaço e cliente só têm id no retrato
function retratoDa(nome: NomeDaDimensao, d: Dimensao): string {
  const estado = ESTADOS_DA_DIMENSAO[d.estado];
  if (d.estado !== "identificada") return estado;
  if (nome === "area") {
    const areas = (d.areas ?? []).map((a) => NOMES_DAS_AREAS[a]).join(", ");
    return areas === "" ? estado : `${estado} (${areas})`;
  }
  if (nome === "direcao")
    return `${estado} (${d.restritaDirecao === true ? "só direção" : "toda a equipe"})`;
  return estado;
}

const idDa = (d: Dimensao) => d.espacoId ?? d.clienteId ?? "";
const simOuNao = (v: boolean) => (v ? "sim" : "não");

// só as dimensões que mudaram; sem "antes" é a primeira gravação e cada dimensão aparece como ficou
export function mudancas(antes: RetratoDePermissao | null | undefined, depois: RetratoDePermissao) {
  const linhas: string[] = [];
  for (const d of DIMENSOES) {
    const rotulo = NOMES_DAS_DIMENSOES[d];
    const novo = retratoDa(d, depois[d]);
    if (antes == null) {
      linhas.push(`${rotulo}: ${novo}`);
      continue;
    }
    const velho = retratoDa(d, antes[d]);
    if (velho !== novo) linhas.push(`${rotulo}: ${velho} → ${novo}`);
    else if (idDa(antes[d]) !== idDa(depois[d]))
      linhas.push(`${rotulo}: trocado por outro ${d === "espaco" ? "espaço" : "cliente"}`);
  }
  if (antes == null) linhas.push(`A revisar: ${simOuNao(depois.aRevisar)}`);
  else if (antes.aRevisar !== depois.aRevisar)
    linhas.push(`A revisar: ${simOuNao(antes.aRevisar)} → ${simOuNao(depois.aRevisar)}`);
  return linhas;
}
