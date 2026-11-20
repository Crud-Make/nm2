import { createRoute } from "@tanstack/react-router";

import { TelaDeContatos } from "@/features/contatos";

import { autenticada } from "./rota-autenticada";

// spec 060: a busca fica na URL; digitar substitui o histórico em vez de empilhar
export const contatos = createRoute({
  getParentRoute: () => autenticada,
  path: "/contatos",
  validateSearch: (busca: Record<string, unknown>): { busca?: string } => ({
    busca: typeof busca.busca === "string" && busca.busca !== "" ? busca.busca : undefined,
  }),
  component: function RotaContatos() {
    const { busca } = contatos.useSearch();
    const navegar = contatos.useNavigate();
    return (
      <TelaDeContatos
        busca={busca ?? ""}
        aoBuscar={(termo) =>
          void navegar({ search: { busca: termo === "" ? undefined : termo }, replace: true })
        }
        aoAbrirConversa={(conversa) =>
          void navegar({ to: "/caixa", search: { aba: "todas", conversa } })
        }
      />
    );
  },
});
