import type { ReactNode } from "react";

import type { Aviso } from "@/features/avisos";
import { FaixaDePropostas, PropostaNoAviso, idDaProposta } from "@/features/propostas";

// avisos e a caixa não importam propostas: quem junta as duas telas é a rota
export function decisaoDaProposta(aviso: Aviso): ReactNode {
  if (aviso.tipo !== "proposta_do_agente") return null;
  const id = idDaProposta(aviso.destino.rota);
  if (id === undefined) return null;
  return <PropostaNoAviso id={id} />;
}

export function faixaDaConversa(conversaId: string): ReactNode {
  return <FaixaDePropostas conversaId={conversaId} />;
}
