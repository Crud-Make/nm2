import { createRoute, lazyRouteComponent } from "@tanstack/react-router";

import { autenticada } from "./rota-autenticada";

// spec 060: a busca fica na URL; digitar substitui o histórico em vez de empilhar
export const contatos = createRoute({
  getParentRoute: () => autenticada,
  path: "/contatos",
  validateSearch: (busca: Record<string, unknown>): { busca?: string } => ({
    busca: typeof busca.busca === "string" && busca.busca !== "" ? busca.busca : undefined,
  }),
  component: lazyRouteComponent(() => import("./telas/contatos"), "RotaContatos"),
});
