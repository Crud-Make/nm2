import { createRoute, lazyRouteComponent } from "@tanstack/react-router";

import { autenticada } from "./rota-autenticada";

// /automacoes?alvo=tarefa: o item Automações da árvore do ClickNM (055-E3); as rotas de automação são do admin
interface BuscaDasAutomacoes {
  alvo?: "conversa" | "tarefa";
}

function lerBusca(busca: Record<string, unknown>): BuscaDasAutomacoes {
  return busca.alvo === "conversa" || busca.alvo === "tarefa" ? { alvo: busca.alvo } : {};
}

export const automacoes = createRoute({
  getParentRoute: () => autenticada,
  path: "/automacoes",
  validateSearch: lerBusca,
  component: lazyRouteComponent(() => import("./telas/automacoes"), "RotaDasAutomacoes"),
});
