import { getRouteApi, useNavigate } from "@tanstack/react-router";

import { PaginaDaAudiencia } from "@/features/audiencias";

const rota = getRouteApi("/autenticada/audiencias/$id");

export function RotaAudiencia() {
  const { id } = rota.useParams();
  const navegar = useNavigate();
  return (
    <PaginaDaAudiencia
      key={id}
      id={id}
      aoVoltar={() => void navegar({ to: "/audiencias" })}
    />
  );
}
