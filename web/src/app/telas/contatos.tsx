import { getRouteApi } from "@tanstack/react-router";

import { TelaDeContatos } from "@/features/contatos";

const rota = getRouteApi("/autenticada/contatos");

export function RotaContatos() {
  const { busca } = rota.useSearch();
  const navegar = rota.useNavigate();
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
}
