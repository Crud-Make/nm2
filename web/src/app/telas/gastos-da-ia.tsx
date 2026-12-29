import { getRouteApi } from "@tanstack/react-router";

import { TelaDeGastosDaIA } from "@/features/gastos-da-ia";

const rota = getRouteApi("/autenticada/gastos-da-ia");

export function RotaGastosDaIA() {
  const { usuario } = rota.useRouteContext();
  return <TelaDeGastosDaIA admin={usuario.papel === "admin"} />;
}
