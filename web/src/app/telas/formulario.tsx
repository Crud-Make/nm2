import { getRouteApi } from "@tanstack/react-router";

import { PaginaDoFormulario } from "@/features/formulario-publico";

const rota = getRouteApi("/f/$token");

export function RotaDoFormulario() {
  const { token } = rota.useParams();
  return <PaginaDoFormulario token={token} />;
}
