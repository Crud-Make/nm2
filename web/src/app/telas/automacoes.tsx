import { getRouteApi } from "@tanstack/react-router";

import { TelaDeAutomacoes } from "@/features/automacoes";

const rota = getRouteApi("/autenticada/automacoes");

export function RotaDasAutomacoes() {
  const { alvo } = rota.useSearch();
  const { usuario } = rota.useRouteContext();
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
}
