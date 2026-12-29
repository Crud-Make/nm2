import { getRouteApi } from "@tanstack/react-router";

import { PaginaDeTrack } from "@/features/captacao";

const rota = getRouteApi("/track");

export function RotaTrack() {
  const { l } = rota.useSearch();
  return <PaginaDeTrack codigo={l} />;
}
