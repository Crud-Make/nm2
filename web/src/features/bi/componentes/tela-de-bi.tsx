import { useState } from "react";

import { PainelPosVenda } from "./painel-pos-venda";
import { type Navegacao, PainelSemana } from "./painel-semana";

const ABAS = [
  { id: "semana", rotulo: "A semana" },
  { id: "pos-venda", rotulo: "Pós-venda" },
] as const;

type Aba = (typeof ABAS)[number]["id"];

export function TelaDeBI(p: Navegacao) {
  const [aba, setAba] = useState<Aba>("semana");
  return (
    <main className="min-w-0 space-y-3 px-4 py-3">
      <h1 className="text-xl font-semibold">Business Intelligence</h1>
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
      <div role="tabpanel">{aba === "semana" ? <PainelSemana {...p} /> : <PainelPosVenda />}</div>
    </main>
  );
}
