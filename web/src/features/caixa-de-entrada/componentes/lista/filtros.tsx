import { cn } from "cn";

import type { Canal } from "@/api/tipos";

import type { FiltrosDaCaixa } from "../../busca";

const canais: { valor: Canal | undefined; rotulo: string }[] = [
  { valor: undefined, rotulo: "Todos" },
  { valor: "whatsapp", rotulo: "WhatsApp" },
  { valor: "instagram", rotulo: "Instagram" },
];

function estiloDoChip(ativo: boolean): string {
  return cn(
    "h-7 pressionar rounded-full px-3 text-[13px] focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
    ativo
      ? "bg-canal-acento-suave font-semibold text-canal-acento-texto"
      : "font-medium text-muted-foreground ring-1 ring-border ring-inset hover:bg-pairar hover:text-foreground",
  );
}

interface Props {
  filtros: FiltrosDaCaixa;
  aoMudar: (mudanca: Partial<FiltrosDaCaixa>) => void;
}

export function Filtros({ filtros, aoMudar }: Props) {
  const soNaoLidas = filtros.naoLidas === 1;
  return (
    <div className="flex flex-wrap items-center gap-1.5">
      <div role="group" aria-label="Canal" className="flex gap-1.5">
        {canais.map(({ valor, rotulo }) => (
          <button
            key={rotulo}
            type="button"
            aria-pressed={filtros.canal === valor}
            className={estiloDoChip(filtros.canal === valor)}
            onClick={() => aoMudar({ canal: valor, conversa: undefined })}
          >
            {rotulo}
          </button>
        ))}
      </div>
      <button
        type="button"
        aria-pressed={soNaoLidas}
        className={cn(estiloDoChip(soNaoLidas), "ml-auto")}
        onClick={() => aoMudar({ naoLidas: soNaoLidas ? undefined : 1 })}
      >
        Só não lidas
      </button>
    </div>
  );
}
