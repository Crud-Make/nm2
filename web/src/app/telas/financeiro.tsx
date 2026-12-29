import { getRouteApi } from "@tanstack/react-router";

import { TelaDoFinanceiro } from "@/features/financeiro";

const rota = getRouteApi("/autenticada/financeiro");

export function RotaFinanceiro() {
  const { usuario } = rota.useRouteContext();
  const { parcela, busca } = rota.useSearch();
  return (
    <TelaDoFinanceiro admin={usuario.papel === "admin"} euId={usuario.id} parcela={parcela} busca={busca} />
  );
}
