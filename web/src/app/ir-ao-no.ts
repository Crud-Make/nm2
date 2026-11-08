import { useCallback } from "react";

import { useNavigate } from "@tanstack/react-router";

import type { Aberto } from "@/features/clicknm";

// ?vis= abre a visualização (055-D); ?tarefa= abre o painel lateral da tarefa (055-B)
export interface Busca {
  vis?: string;
  tarefa?: string;
}

export function lerBusca(busca: Record<string, unknown>): Busca {
  const lida: Busca = {};
  if (typeof busca.vis === "string") lida.vis = busca.vis;
  if (typeof busca.tarefa === "string") lida.tarefa = busca.tarefa;
  return lida;
}

// replace: o link do aviso (/clicknm/paineis/<id>) troca a entrada no histórico, como o da tarefa
export function useIrPara() {
  const navegar = useNavigate();
  return useCallback(
    (aberto: Aberto, search: Busca, replace = false) => {
      if (aberto.tipo === "tudo") return void navegar({ to: "/clicknm/tudo", search, replace });
      if (aberto.tipo === "minhas") return void navegar({ to: "/clicknm/minhas", search, replace });
      const params = { id: aberto.id };
      if (aberto.tipo === "espaco") {
        return void navegar({ to: "/clicknm/espacos/$id", params, search, replace });
      }
      if (aberto.tipo === "pasta") {
        return void navegar({ to: "/clicknm/pastas/$id", params, search, replace });
      }
      void navegar({
        to: "/clicknm/listas/$listaId",
        params: { listaId: aberto.id },
        search,
        replace,
      });
    },
    [navegar],
  );
}
