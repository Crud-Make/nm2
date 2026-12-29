import { getRouteApi } from "@tanstack/react-router";

import { TelaDeBI } from "@/features/bi";

const rota = getRouteApi("/autenticada/bi");

export function RotaBI() {
  const navegar = rota.useNavigate();
  return (
    <TelaDeBI
      aoAbrirConversa={(conversa) =>
        void navegar({ to: "/caixa", search: { aba: "todas", conversa } })
      }
      aoAbrirCaixa={() => void navegar({ to: "/caixa", search: { aba: "fila" } })}
    />
  );
}
