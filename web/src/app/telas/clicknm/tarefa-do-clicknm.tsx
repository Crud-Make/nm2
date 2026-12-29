import { useCallback } from "react";

import { getRouteApi, useNavigate } from "@tanstack/react-router";

import { AbrirTarefa } from "@/features/clicknm";

const rota = getRouteApi("/autenticada/clicknm/tarefas/$tarefaId");

export function RotaDaTarefa() {
  const { tarefaId } = rota.useParams();
  const navegar = useNavigate();
  const aoAchar = useCallback(
    (listaId: string, id: string) =>
      void navegar({
        to: "/clicknm/listas/$listaId",
        params: { listaId },
        search: { tarefa: id },
        replace: true,
      }),
    [navegar],
  );
  return <AbrirTarefa tarefaId={tarefaId} aoAchar={aoAchar} />;
}
