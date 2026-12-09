import { createRoute } from "@tanstack/react-router";

import { EnsinarOAgente } from "@/features/chat";

import { autenticada } from "./rota-autenticada";

// abertura do app do celular (manifest.webmanifest): só a conversa de ensinar o agente, tela cheia (spec 064)
export const treinar = createRoute({
  getParentRoute: () => autenticada,
  path: "/treinar",
  component: () => (
    <main className="h-dvh p-2">
      <EnsinarOAgente altura="h-full" />
    </main>
  ),
});
