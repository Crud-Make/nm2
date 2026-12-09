import { createRoute, redirect } from "@tanstack/react-router";

import { EnsinarOAgente } from "@/features/chat";

import { opcoesSessao } from "@/features/login";

import { raiz, VOLTA } from "./rota-autenticada";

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
  component: () => (
    <main className="h-dvh bg-background p-2">
      <EnsinarOAgente altura="h-full" dica={false} />
    </main>
  ),
});
