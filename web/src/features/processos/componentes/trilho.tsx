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
    <div className="inline-flex flex-wrap items-center gap-0.5 self-start rounded-lg border bg-muted/60 p-0.5">
      {ABAS.map((aba) => {
        const ativa = area === aba.area;
        return (
          <button
            key={aba.area}
            type="button"
            aria-pressed={ativa}
            onClick={() => aoEscolher(aba.area)}
            className={cn(
              "h-7 rounded-md px-3 text-xs font-medium",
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
