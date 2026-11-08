import { useQueries } from "@tanstack/react-query";

import { useArvore } from "../../api/arvore";
import type { Espaco } from "../../api/tipos";
import { visualizacoesDo, type DonoVisualizacao, type Visualizacao } from "../../api/visualizacoes";
import type { Aberto } from "../no-aberto";

// o contrato não tem GET da visualização pelo id: o painel se acha nas visualizações de cada nó,
// primeiro escritório, espaços e pastas (onde os painéis costumam morar), depois as listas
function donosDe(espacos: readonly Espaco[]) {
  const pastas = espacos.flatMap((e) => e.pastas);
  const listas = [...espacos.flatMap((e) => e.listas), ...pastas.flatMap((p) => p.listas)];
  const primeiro: DonoVisualizacao[] = [
    { tipo: "escritorio" },
    ...espacos.map((e) => ({ tipo: "espaco" as const, id: e.id })),
    ...pastas.map((p) => ({ tipo: "pasta" as const, id: p.id })),
  ];
  return { primeiro, depois: listas.map((l) => ({ tipo: "lista" as const, id: l.id })) };
}

interface Busca {
  achado: Visualizacao | undefined;
  terminou: boolean;
  falhou: boolean;
}

function useBuscaEm(donos: readonly DonoVisualizacao[], visId: string, ativa: boolean): Busca {
  return useQueries({
    queries: donos.map((d) => ({ ...visualizacoesDo(d), enabled: ativa })),
    combine: (r) => ({
      achado: r.flatMap((q) => q.data ?? []).find((v) => v.id === visId && v.tipo === "painel"),
      terminou: ativa && r.every((q) => !q.isPending),
      falhou: r.some((q) => q.isError),
    }),
  });
}

export type PainelPorId =
  | { estado: "procurando" }
  | { estado: "achado"; vis: Visualizacao }
  | { estado: "nenhum"; falhou: boolean };

export function usePainelPorId(visId: string): PainelPorId {
  const arvore = useArvore();
  const { primeiro, depois } = donosDe(arvore.data ?? []);
  const a = useBuscaEm(primeiro, visId, arvore.isSuccess);
  const b = useBuscaEm(depois, visId, a.terminou && a.achado === undefined);
  const vis = a.achado ?? b.achado;
  if (vis !== undefined) return { estado: "achado", vis };
  if (arvore.isError) return { estado: "nenhum", falhou: true };
  if (b.terminou || (a.terminou && depois.length === 0)) {
    return { estado: "nenhum", falhou: a.falhou || b.falhou };
  }
  return { estado: "procurando" };
}

// o nó onde o painel abre com ?vis=: o do escritório vai para "Todas" ou "Minhas tarefas"
export function abertoDe(vis: Visualizacao): Aberto {
  const { dono } = vis;
  if (dono.tipo === "escritorio" || dono.id === undefined) {
    return { tipo: vis.minhas ? "minhas" : "tudo" };
  }
  return { tipo: dono.tipo, id: dono.id };
}
