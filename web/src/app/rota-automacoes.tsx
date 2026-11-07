import { createRoute } from "@tanstack/react-router";

import { TelaDeAutomacoes } from "@/features/automacoes";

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
  component: function RotaDasAutomacoes() {
    const { alvo } = automacoes.useSearch();
    const { usuario } = automacoes.useRouteContext();
    return (
      <main className="max-w-5xl space-y-6 p-4 md:px-10 md:py-8">
        <h1 className="text-lg font-semibold">Automações</h1>
        {usuario.papel === "admin" ? (
          <TelaDeAutomacoes key={alvo ?? "todas"} alvo={alvo} />
        ) : (
          <p className="text-sm text-muted-foreground">
            Só o administrador do escritório monta as regras de automação.
          </p>
        )}
      </main>
    );
  },
});
