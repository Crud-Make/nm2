import type { ReactNode } from "react";

import type { Aviso } from "@/features/avisos";
import { EscolhaDasAbertas, listaDaRota } from "@/features/clicknm";
import { FaixaDePropostas, PropostaNoAviso, idDaProposta } from "@/features/propostas";

// avisos e a caixa não importam propostas: quem junta as duas telas é a rota
export function decisaoDaProposta(aviso: Aviso): ReactNode {
  if (aviso.tipo === "sprint_fechou") return decisaoDaSprint(aviso);
  if (aviso.tipo !== "proposta_do_agente") return null;
  const id = idDaProposta(aviso.destino.rota);
  if (id === undefined) return null;
  return <PropostaNoAviso id={id} />;
}

export function faixaDaConversa(conversaId: string): ReactNode {
  return <FaixaDePropostas conversaId={conversaId} />;
}

// sprint_fechou (055-J): a escolha entre mover e manter as abertas, para quem alcança a lista (gestor)
function decisaoDaSprint(aviso: Aviso): ReactNode {
  if (aviso.status !== "aberto" || aviso.destino.semPermissao) return null;
  const listaId = listaDaRota(aviso.destino.rota);
  if (listaId === undefined) return null;
  return <EscolhaDasAbertas listaId={listaId} />;
}
