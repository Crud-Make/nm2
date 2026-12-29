import { getRouteApi } from "@tanstack/react-router";

import { PaginaDeAgendar } from "@/features/agendar";

const rota = getRouteApi("/agendar/$token");

export function RotaAgendar() {
  const { token } = rota.useParams();
  return <PaginaDeAgendar token={token} />;
}
