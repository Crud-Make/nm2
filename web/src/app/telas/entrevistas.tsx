import { getRouteApi } from "@tanstack/react-router";

import { TelaDeEntrevistas } from "@/features/entrevistas";

const rota = getRouteApi("/autenticada/interviews");

export function RotaEntrevistas() {
  const { usuario } = rota.useRouteContext();
  return <TelaDeEntrevistas admin={usuario.papel === "admin"} />;
}
