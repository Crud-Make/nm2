import { createRoute } from "@tanstack/react-router";

import { EnsinarOAgente } from "@/features/chat";

import { autenticada } from "./rota-autenticada";

// abertura do app do celular (manifest.webmanifest): o Agente da equipe em tela cheia, que responde, faz e aprende (specs 057, 063 e 064)
export const treinar = createRoute({
  getParentRoute: () => autenticada,
  path: "/treinar",
  component: () => (
    <main className="h-dvh p-2">
      <EnsinarOAgente altura="h-full" dica={false} />
    </main>
  ),
});
