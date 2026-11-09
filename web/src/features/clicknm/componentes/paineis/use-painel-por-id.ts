import { useQuery } from "@tanstack/react-query";

import { ehStatus } from "@/api/erro";

import { visualizacaoPorId, type Visualizacao } from "../../api/visualizacoes";
import type { Aberto } from "../no-aberto";

export type PainelPorId =
  | { estado: "procurando" }
  | { estado: "achado"; vis: Visualizacao }
  | { estado: "nenhum"; falhou: boolean };

// GET /v1/clicknm/visualizacoes/{id} já traz o dono: sem buscar nó por nó (055-I2). 404 = não existe mais (ou sem
// acesso); outro erro é falha de verdade (rede, 500...).
export function usePainelPorId(visId: string): PainelPorId {
  const q = useQuery(visualizacaoPorId(visId));
  if (q.data !== undefined) {
    if (q.data.tipo !== "painel") return { estado: "nenhum", falhou: false };
    return { estado: "achado", vis: q.data };
  }
  if (q.isPending) return { estado: "procurando" };
  return { estado: "nenhum", falhou: q.isError && !ehStatus(q.error, 404) };
}

// o nó onde o painel abre com ?vis=: o do escritório vai para "Todas" ou "Minhas tarefas"
export function abertoDe(vis: Visualizacao): Aberto {
  const { dono } = vis;
  if (dono.tipo === "escritorio" || dono.id === undefined) {
    return { tipo: vis.minhas ? "minhas" : "tudo" };
  }
  return { tipo: dono.tipo, id: dono.id };
}
