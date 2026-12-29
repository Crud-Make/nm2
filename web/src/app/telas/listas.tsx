import { getRouteApi } from "@tanstack/react-router";

import { TelaDeListas } from "@/features/listas-da-plataforma";

const rota = getRouteApi("/autenticada/listas");

export function RotaListas() {
  const { usuario } = rota.useRouteContext();
  return <TelaDeListas admin={usuario.papel === "admin"} />;
}
