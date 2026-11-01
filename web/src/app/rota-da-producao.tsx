import { createRoute, type AnyRoute } from "@tanstack/react-router";

import { TelaDeProducao } from "@/features/producao-juridica";

// fora do router.tsx, que está no limite de linhas
export function criarRotaDaProducao<Pai extends AnyRoute>(pai: Pai) {
  return createRoute({
    getParentRoute: () => pai,
    path: "/producao-juridica",
    component: TelaDeProducao,
  });
}
