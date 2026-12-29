import { getRouteApi } from "@tanstack/react-router";

import { TelaDaEquipe } from "@/features/equipe";

const rota = getRouteApi("/autenticada/equipe");

export function RotaEquipe() {
  const { usuario } = rota.useRouteContext();
  return <TelaDaEquipe admin={usuario.papel === "admin"} />;
}
