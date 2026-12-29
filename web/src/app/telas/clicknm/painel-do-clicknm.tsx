import { getRouteApi } from "@tanstack/react-router";

import { AbrirPainel } from "@/features/clicknm";

import { useIrParaOPainel } from "../../ir-ao-no";

const rota = getRouteApi("/autenticada/clicknm/paineis/$visId");

export function RotaDoPainel() {
  const { visId } = rota.useParams();
  return <AbrirPainel visId={visId} aoAchar={useIrParaOPainel(true)} />;
}
