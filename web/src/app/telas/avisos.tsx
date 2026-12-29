import { useNavigate } from "@tanstack/react-router";

import { CentralDeAvisos } from "@/features/avisos";

import { decisaoDaProposta } from "../juntar-propostas";

export function RotaAvisos() {
  const navegar = useNavigate();
  // o destino vem pronto do servidor (spec 013, critério 6); o front só navega
  return (
    <CentralDeAvisos
      aoAbrir={(rota) => void navegar({ href: rota })}
      decisaoDaProposta={decisaoDaProposta}
    />
  );
}
