import { createRoute } from "@tanstack/react-router";

import { PaginaPublica, TelaDeEntrevistas } from "@/features/entrevistas";

import { autenticada, raiz } from "./rota-autenticada";

// sem sessão: o token do link identifica o candidato (spec 048, parte a)
export const entrevistaPublica = createRoute({
  getParentRoute: () => raiz,
  path: "/interview/$token",
  component: function RotaDaFoto() {
    const { token } = entrevistaPublica.useParams();
    return <PaginaPublica token={token} />;
  },
});

const entrevistas = createRoute({
  getParentRoute: () => autenticada,
  path: "/interviews",
  component: function RotaEntrevistas() {
    const { usuario } = entrevistas.useRouteContext();
    return <TelaDeEntrevistas admin={usuario.papel === "admin"} />;
  },
});

export const rotasDeEntrevistas = [entrevistas] as const;
