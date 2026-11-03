import { createRoute } from "@tanstack/react-router";

import { PaginaDeAgendar } from "@/features/agendar";

import { raiz } from "./rota-autenticada";

// pública, sem login: o cliente abre pelo link que recebeu no WhatsApp (spec 047, parte A)
export const agendar = createRoute({
  getParentRoute: () => raiz,
  path: "/agendar/$token",
  component: function RotaAgendar() {
    const { token } = agendar.useParams();
    return <PaginaDeAgendar token={token} />;
  },
});
