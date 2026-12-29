import { getRouteApi } from "@tanstack/react-router";

import { TelaDeTemplates } from "@/features/templates";

const rota = getRouteApi("/autenticada/templates");

export function RotaTemplates() {
  const { usuario } = rota.useRouteContext();
  return <TelaDeTemplates admin={usuario.papel === "admin"} />;
}
