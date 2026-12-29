import { createRoute, lazyRouteComponent } from "@tanstack/react-router";

import { autenticada } from "./rota-autenticada";

// o link do aviso painel_mencao (055-I2): acha o nó do painel e abre ele lá
const painelDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/paineis/$visId",
  component: lazyRouteComponent(() => import("./telas/clicknm/painel-do-clicknm"), "RotaDoPainel"),
});

// a tela cheia de editar o layout do painel (055-I2, item 57); "Sair" volta ao painel com os dados
const layoutDoPainel = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/paineis/$visId/layout",
  component: lazyRouteComponent(() => import("./telas/clicknm/layout-do-painel"), "RotaDoLayout"),
});

export const rotasDePaineis = [painelDoClicknm, layoutDoPainel] as const;
