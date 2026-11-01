import { createRoute, getRouteApi, type AnyRoute } from "@tanstack/react-router";

import { TelaDaControladoria } from "@/features/controladoria";

const autenticada = getRouteApi("/autenticada");

function PaginaDaControladoria() {
  const { usuario } = autenticada.useRouteContext();
  return <TelaDaControladoria admin={usuario.papel === "admin"} />;
}

// fora do router.tsx, que já está no limite de linhas
export function rotaDaControladoria<Pai extends AnyRoute>(pai: Pai) {
  return createRoute({
    getParentRoute: () => pai,
    path: "/controladoria",
    component: PaginaDaControladoria,
  });
}
