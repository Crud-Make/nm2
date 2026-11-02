import { useState } from "react";

import { type Navegacao, PainelSemana } from "./painel-semana";

const ABAS = [
  { id: "semana", rotulo: "A semana" },
  { id: "pos-venda", rotulo: "Pós-venda" },
] as const;

type Aba = (typeof ABAS)[number]["id"];

export function TelaDeBI(p: Navegacao) {
  const [aba, setAba] = useState<Aba>("semana");
  return (
    <main className="min-w-0 space-y-4 p-4">
      <h1 className="text-lg font-semibold">Business Intelligence</h1>
      <div role="tablist" className="flex flex-wrap gap-1 border-b">
        {ABAS.map((a) => (
          <button
            key={a.id}
            type="button"
            role="tab"
            aria-selected={aba === a.id}
            onClick={() => setAba(a.id)}
            className="-mb-px border-b-2 border-transparent px-3 py-2 text-sm text-muted-foreground hover:text-foreground aria-selected:border-canal-acento aria-selected:font-medium aria-selected:text-foreground"
          >
            {a.rotulo}
          </button>
        ))}
      </div>
      <div role="tabpanel">
        {aba === "semana" ? (
          <PainelSemana {...p} />
        ) : (
          <div className="rounded-lg border border-dashed p-6">
            <p className="text-sm font-medium">Pós-venda</p>
            <p className="mt-1 text-sm text-muted-foreground">Ainda não disponível.</p>
          </div>
        )}
      </div>
    </main>
  );
}
