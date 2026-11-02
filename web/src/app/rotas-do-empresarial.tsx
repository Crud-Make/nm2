import { createRoute } from "@tanstack/react-router";

import { TelaDeMarketing } from "@/features/marketing";

import { autenticada } from "./rota-autenticada";

const marketing = createRoute({
  getParentRoute: () => autenticada,
  path: "/marketing",
  component: function RotaMarketing() {
    return <TelaDeMarketing />;
  },
});

export const rotasDoEmpresarial = [marketing] as const;
