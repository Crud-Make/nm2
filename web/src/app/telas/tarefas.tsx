import { getRouteApi } from "@tanstack/react-router";

import { TelaDeTarefas } from "@/features/tarefas";

const rota = getRouteApi("/autenticada/tarefas");

export function RotaTarefas() {
  const { aberto } = rota.useSearch();
  const { usuario } = rota.useRouteContext();
  return <TelaDeTarefas aberto={aberto} euId={usuario.id} />;
}
