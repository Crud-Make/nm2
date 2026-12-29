import { getRouteApi } from "@tanstack/react-router";

import { TelaDeRespostasRapidas } from "@/features/respostas-rapidas";

const rota = getRouteApi("/autenticada/respostas-rapidas");

export function RotaRespostasRapidas() {
  const { usuario } = rota.useRouteContext();
  return <TelaDeRespostasRapidas gestor={usuario.papel !== "atendente"} />;
}
