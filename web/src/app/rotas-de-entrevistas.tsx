import { createRoute, lazyRouteComponent } from "@tanstack/react-router";

import { autenticada, raiz } from "./rota-autenticada";

// sem sessão: o token do link identifica o candidato (spec 048, parte a)
export const entrevistaPublica = createRoute({
  getParentRoute: () => raiz,
  path: "/interview/$token",
  component: lazyRouteComponent(() => import("./telas/entrevista-publica"), "RotaDaFoto"),
});

const entrevistas = createRoute({
  getParentRoute: () => autenticada,
  path: "/interviews",
  component: lazyRouteComponent(() => import("./telas/entrevistas"), "RotaEntrevistas"),
});

export const rotasDeEntrevistas = [entrevistas] as const;
