import { cn } from "cn";
import type { KeyboardEvent } from "react";

import { useContagem } from "../../api/conversas";
import type { Aba, FiltrosDaCaixa } from "../../busca";

const abas: { valor: Aba; rotulo: string }[] = [
  { valor: "precisa", rotulo: "Precisa de você" },
  { valor: "todas", rotulo: "Todas" },
];

interface Props {
  ativa: Aba;
  filtros: FiltrosDaCaixa;
  aoMudar: (aba: Aba) => void;
  idDoPainel: string;
}

export function Abas({ ativa, filtros, aoMudar, idDoPainel }: Props) {
  // setas trocam de aba, como no padrão de abas do WAI-ARIA
  function aoTeclar(evento: KeyboardEvent<HTMLDivElement>) {
    if (evento.key !== "ArrowLeft" && evento.key !== "ArrowRight") return;
    const i = abas.findIndex((a) => a.valor === ativa);
    const passo = evento.key === "ArrowRight" ? 1 : -1;
    const proxima = abas[(i + passo + abas.length) % abas.length]?.valor ?? ativa;
    aoMudar(proxima);
    evento.currentTarget.querySelector<HTMLButtonElement>(`[data-aba="${proxima}"]`)?.focus();
  }
  return (
    <div role="tablist" aria-label="Conversas" className="flex gap-6" onKeyDown={aoTeclar}>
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
            "-mb-px flex h-11 items-center gap-2 border-b-2 text-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
            ativa === valor
              ? "border-canal-acento font-semibold text-foreground"
              : "border-transparent font-medium text-muted-foreground hover:text-foreground",
          )}
        >
          {rotulo}
          <Contador aba={valor} filtros={filtros} />
        </button>
      ))}
    </div>
  );
}

function Contador({ aba, filtros }: { aba: Aba; filtros: FiltrosDaCaixa }) {
  const contagem = useContagem(filtros);
  if (contagem.data === undefined) return null;
  const total = contagem.data[aba];
  const chama = aba === "precisa" && total > 0;
  return (
    <span
      className={cn(
        "text-xs tabular-nums",
        chama
          ? "grid h-5 min-w-5 place-items-center rounded-full bg-atencao-fundo px-1.5 font-semibold text-atencao"
          : "text-muted-foreground",
      )}
    >
      {total}
      <span className="sr-only"> conversas</span>
    </span>
  );
}
