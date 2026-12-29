import { getRouteApi } from "@tanstack/react-router";

import { EditarLayoutDoPainel } from "@/features/clicknm";

import { useIrParaOPainel } from "../../ir-ao-no";

const rota = getRouteApi("/autenticada/clicknm/paineis/$visId/layout");

export function RotaDoLayout() {
  const { visId } = rota.useParams();
  return <EditarLayoutDoPainel visId={visId} aoSair={useIrParaOPainel(false)} />;
}
