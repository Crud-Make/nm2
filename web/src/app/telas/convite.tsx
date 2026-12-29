import { getRouteApi, useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { AceitarConvite } from "@/features/equipe";
import { trocarDePessoa } from "@/features/login";

const rota = getRouteApi("/convite");

export function RotaConvite() {
  const navegar = useNavigate();
  const { queryClient } = rota.useRouteContext();
  // lê o token uma vez e o tira da URL (histórico, print de tela)
  const [token] = useState(() => {
    const lido = window.location.hash.slice(1);
    window.history.replaceState(null, "", window.location.pathname);
    return lido;
  });
  return (
    <AceitarConvite
      token={token}
      aoEntrar={(eu) => {
        trocarDePessoa(queryClient, eu);
        void navegar({ to: "/caixa", search: { aba: "fila" } });
      }}
    />
  );
}
