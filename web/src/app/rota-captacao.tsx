import { createRoute } from "@tanstack/react-router";

import { PaginaDeTrack, TelaDeLinksUtm } from "@/features/captacao";

import { autenticada, raiz } from "./rota-autenticada";

// pública, sem login: quem clica no link da campanha cai aqui (spec 047, parte B2)
export const track = createRoute({
  getParentRoute: () => raiz,
  path: "/track",
  validateSearch: (busca: Record<string, unknown>): { l: string } => ({
    l: typeof busca.l === "string" ? busca.l : "",
  }),
  component: function RotaTrack() {
    const { l } = track.useSearch();
    return <PaginaDeTrack codigo={l} />;
  },
});

// logada e fora do menu, como no NM ONE (App.tsx:140-142) (spec 047, parte B1)
export const geradorUtm = createRoute({
  getParentRoute: () => autenticada,
  path: "/utm-generator",
  component: TelaDeLinksUtm,
});
