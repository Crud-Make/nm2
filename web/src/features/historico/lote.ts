import { z } from "zod";

import type { Lote } from "./api/permissoes";
import { DIMENSOES, type Area, type Dimensao, type NomeDaDimensao } from "./api/tipos";
import { NOMES_DAS_DIMENSOES } from "./formatacao";

export interface Edicao {
  estado: Dimensao["estado"];
  valor: string; // espacoId ou clienteId, escolhido no seletor
  nome?: string; // o nome mostrado do espaço ou cliente escolhido
  areas: Area[];
  direcao: boolean;
}

export type Edicoes = Partial<Record<NomeDaDimensao, Edicao>>;

const uuid = z.uuid();

type Montado =
  | { ok: true; dimensoes: Omit<Lote, "idsExternos" | "versaoPermissoes"> }
  | { ok: false; erro: string };

function dimensao(nome: NomeDaDimensao, e: Edicao): Dimensao | string {
  if (e.estado !== "identificada") return { estado: e.estado };
  const rotulo = NOMES_DAS_DIMENSOES[nome];
  if (nome === "area")
    return e.areas.length > 0 ? { estado: e.estado, areas: e.areas } : "Marque ao menos uma área.";
  if (nome === "direcao") return { estado: e.estado, restritaDirecao: e.direcao };
  const valor = e.valor.trim();
  if (!uuid.safeParse(valor).success) return `${rotulo}: escolha na lista.`;
  return nome === "espaco"
    ? { estado: e.estado, espacoId: valor }
    : { estado: e.estado, clienteId: valor };
}

// só as dimensões escolhidas vão no corpo; "não alterar" fica de fora
export function montarDimensoes(edicoes: Edicoes): Montado {
  const dimensoes: Partial<Record<NomeDaDimensao, Dimensao>> = {};
  for (const nome of DIMENSOES) {
    const e = edicoes[nome];
    if (e === undefined) continue;
    const d = dimensao(nome, e);
    if (typeof d === "string") return { ok: false, erro: d };
    dimensoes[nome] = d;
  }
  if (Object.keys(dimensoes).length === 0)
    return { ok: false, erro: "Escolha ao menos uma dimensão." };
  return { ok: true, dimensoes };
}
