import { createRoute, lazyRouteComponent } from "@tanstack/react-router";

import { raiz } from "./rota-autenticada";

// pública, sem login: o cliente abre pelo link que recebeu no WhatsApp (spec 047, parte A)
export const agendar = createRoute({
  getParentRoute: () => raiz,
  path: "/agendar/$token",
  component: lazyRouteComponent(() => import("./telas/agendar"), "RotaAgendar"),
});
