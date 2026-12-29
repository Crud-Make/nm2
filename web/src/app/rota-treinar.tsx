import { createRoute, lazyRouteComponent, redirect } from "@tanstack/react-router";

import { opcoesSessao } from "@/features/login";

import { raiz } from "./rota-autenticada";
import { VOLTA } from "./telas/volta-do-login";

// abertura do app do celular (manifest.webmanifest): só o Agente da equipe, sem o menu do sistema,
// que responde, faz e aprende (specs 057, 063 e 064)
export const treinar = createRoute({
  getParentRoute: () => raiz,
  path: "/treinar",
  beforeLoad: async ({ context }) => {
    if ((await context.queryClient.ensureQueryData(opcoesSessao)) === null) {
      sessionStorage.setItem(VOLTA, "/treinar");
      throw redirect({ to: "/login" });
    }
  },
  component: lazyRouteComponent(() => import("./telas/treinar"), "RotaTreinar"),
});
