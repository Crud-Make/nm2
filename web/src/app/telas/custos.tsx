import { getRouteApi } from "@tanstack/react-router";

import { TelaDeCustos } from "@/features/custos";

const rota = getRouteApi("/autenticada/custos");

export function RotaCustos() {
  const { usuario } = rota.useRouteContext();
  return <TelaDeCustos admin={usuario.papel === "admin"} />;
}
