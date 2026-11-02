import { createRoute } from "@tanstack/react-router";

import { TelaDeMarketing } from "@/features/marketing";

import { autenticada } from "./rota-autenticada";

const marketing = createRoute({
  getParentRoute: () => autenticada,
  path: "/marketing",
  component: function RotaMarketing() {
    const { usuario } = marketing.useRouteContext();
    return <TelaDeMarketing euId={usuario.id} admin={usuario.papel === "admin"} />;
  },
});

export const rotasDoEmpresarial = [marketing] as const;
