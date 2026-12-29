import { createRoute, lazyRouteComponent } from "@tanstack/react-router";

import { autenticada } from "./rota-autenticada";

const marketing = createRoute({
  getParentRoute: () => autenticada,
  path: "/marketing",
  component: lazyRouteComponent(() => import("./telas/marketing"), "RotaMarketing"),
});

const bi = createRoute({
  getParentRoute: () => autenticada,
  path: "/bi",
  component: lazyRouteComponent(() => import("./telas/bi"), "RotaBI"),
});

const painel = createRoute({
  getParentRoute: () => autenticada,
  path: "/dashboard",
  component: lazyRouteComponent(() => import("./telas/painel"), "RotaDoPainel"),
});

export const rotasDoEmpresarial = [marketing, bi, painel] as const;
