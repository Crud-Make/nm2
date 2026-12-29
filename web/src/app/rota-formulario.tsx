import { createRoute, lazyRouteComponent } from "@tanstack/react-router";

import { raiz } from "./rota-autenticada";

// pública, sem login: quem recebeu o link do formulário do ClickNM (spec 055-F)
export const formularioPublico = createRoute({
  getParentRoute: () => raiz,
  path: "/f/$token",
  component: lazyRouteComponent(() => import("./telas/formulario"), "RotaDoFormulario"),
});
