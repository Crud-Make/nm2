import { cn } from "cn";

import type { Area } from "../busca";

const ABAS: { area: Area; nome: string }[] = [
  { area: "painel", nome: "Painel" },
  { area: "processos", nome: "Processos" },
  { area: "movimentacoes", nome: "Movimentações" },
  { area: "prazos", nome: "Prazos e audiências" },
  { area: "jurimetria", nome: "Jurimetria" },
  { area: "emails", nome: "E-mails conectados" },
];

export function Trilho({ area, aoEscolher }: { area: Area; aoEscolher: (area: Area) => void }) {
  return (
    <div className="inline-flex flex-wrap items-center gap-1 rounded-xl border bg-muted/60 p-1">
      {ABAS.map((aba) => {
        const ativa = area === aba.area;
        return (
          <button
            key={aba.area}
            type="button"
            aria-pressed={ativa}
            onClick={() => aoEscolher(aba.area)}
            className={cn(
              "h-9 rounded-lg px-3.5 text-xs font-medium",
              ativa
                ? "bg-card text-foreground shadow-sm ring-1 ring-border"
                : "text-muted-foreground hover:text-foreground",
            )}
          >
            {aba.nome}
          </button>
        );
      })}
    </div>
  );
}
