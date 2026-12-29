import { getRouteApi } from "@tanstack/react-router";

import { PaginaDaAgenda } from "@/features/agenda";

const rota = getRouteApi("/autenticada/agenda");

export function RotaAgenda() {
  const { usuario } = rota.useRouteContext();
  return (
    <PaginaDaAgenda admin={usuario.papel === "admin"} euId={usuario.id} />
  );
}
