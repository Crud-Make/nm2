import { createRoute } from "@tanstack/react-router";

import { PaginaDoFormulario } from "@/features/formulario-publico";

import { raiz } from "./rota-autenticada";

// pública, sem login: quem recebeu o link do formulário do ClickNM (spec 055-F)
export const formularioPublico = createRoute({
  getParentRoute: () => raiz,
  path: "/f/$token",
  component: function RotaDoFormulario() {
    const { token } = formularioPublico.useParams();
    return <PaginaDoFormulario token={token} />;
  },
});
