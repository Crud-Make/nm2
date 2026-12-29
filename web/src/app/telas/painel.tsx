import { getRouteApi, useNavigate } from "@tanstack/react-router";

import { MeuPainel } from "@/features/painel";

import { slotsDoPainel } from "../slots-do-painel";
import { useAmbiente } from "../use-ambiente";

const rota = getRouteApi("/autenticada/dashboard");

export function RotaDoPainel() {
  const { ambiente } = useAmbiente();
  const { usuario } = rota.useRouteContext();
  const admin = usuario.papel === "admin";
  const navegar = useNavigate();
  // spec 096: o destino da pendência (/controladoria/<id>?aba=..., /tarefas?aberto=...) vai pelo router
  const abrir = (destino: string) => void navegar({ href: destino });
  return (
    <MeuPainel ambiente={ambiente} admin={admin} slots={slotsDoPainel(usuario.id, admin, abrir)} />
  );
}
