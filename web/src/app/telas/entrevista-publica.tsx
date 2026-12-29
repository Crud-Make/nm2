import { getRouteApi } from "@tanstack/react-router";

import { PaginaPublica } from "@/features/entrevistas";

const rota = getRouteApi("/interview/$token");

export function RotaDaFoto() {
  const { token } = rota.useParams();
  return <PaginaPublica token={token} />;
}
