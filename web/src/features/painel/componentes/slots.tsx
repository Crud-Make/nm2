import { createContext, useContext, type ReactNode } from "react";

import type { Periodo } from "../api/painel";

type StatusDaTarefa = "pendente" | "em_andamento" | "concluida";

// spec 072: peças de outras features (tarefas, audiências, financeiro) que a camada app/ monta e passa aqui
export interface SlotsDoPainel {
  novaTarefa?: (p: { aoFechar: () => void }) => ReactNode;
  acoesDaTarefa?: (p: { id: string; status: StatusDaTarefa }) => ReactNode;
  preparoDaAudiencia?: (p: { audienciaId: string }) => ReactNode;
  metaEEquipe?: (p: { periodo: Periodo }) => ReactNode;
  // spec 096: leva ao destino de uma pendência pelo router (sem ele, o link recarrega a página)
  abrir?: (destino: string) => void;
}

const Contexto = createContext<SlotsDoPainel>({});

export function SlotsProvider({ slots, children }: { slots: SlotsDoPainel; children: ReactNode }) {
  return <Contexto.Provider value={slots}>{children}</Contexto.Provider>;
}

export function useSlots(): SlotsDoPainel {
  return useContext(Contexto);
}
