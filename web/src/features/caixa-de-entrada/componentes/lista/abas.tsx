import { cn } from "cn";
import type { KeyboardEvent } from "react";

import type { Aba } from "../../busca";

const abas: { valor: Aba; rotulo: string }[] = [
  { valor: "precisa", rotulo: "Precisa de você" },
  { valor: "todas", rotulo: "Todas" },
];

interface Props {
  ativa: Aba;
  aoMudar: (aba: Aba) => void;
  idDoPainel: string;
}

export function Abas({ ativa, aoMudar, idDoPainel }: Props) {
  // setas trocam de aba, como no padrão de abas do WAI-ARIA
  function aoTeclar(evento: KeyboardEvent<HTMLDivElement>) {
    if (evento.key !== "ArrowLeft" && evento.key !== "ArrowRight") return;
    const proxima = ativa === "precisa" ? "todas" : "precisa";
    aoMudar(proxima);
    evento.currentTarget.querySelector<HTMLButtonElement>(`[data-aba="${proxima}"]`)?.focus();
  }
  return (
    <div role="tablist" aria-label="Conversas" className="flex gap-5" onKeyDown={aoTeclar}>
      {abas.map(({ valor, rotulo }) => (
        <button
          key={valor}
          type="button"
          role="tab"
          data-aba={valor}
          aria-selected={ativa === valor}
          aria-controls={idDoPainel}
          tabIndex={ativa === valor ? 0 : -1}
          onClick={() => aoMudar(valor)}
          className={cn(
            "-mb-px border-b-2 pb-2.5 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
            ativa === valor
              ? "border-foreground text-foreground"
              : "border-transparent text-muted-foreground hover:text-foreground",
          )}
        >
          {rotulo}
        </button>
      ))}
    </div>
  );
}
