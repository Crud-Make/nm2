import { cn } from "cn";
import type { KeyboardEvent } from "react";

import { useContagem } from "../../api/conversas";
import type { Aba, FiltrosDaCaixa } from "../../busca";

// ordem da spec 012, item 1; o rótulo do atendimento automático nunca é "IA" (item 4)
const abas: { valor: Aba; rotulo: string }[] = [
  { valor: "fila", rotulo: "Fila" },
  { valor: "minhas", rotulo: "Minhas" },
  { valor: "automatico", rotulo: "Automático" },
  { valor: "todas", rotulo: "Todas" },
];

interface Props {
  ativa: Aba;
  filtros: FiltrosDaCaixa;
  aoMudar: (aba: Aba) => void;
  idDoPainel: string;
}

// setas trocam de aba, como no padrão de abas do WAI-ARIA
function trocarPelaSeta(
  evento: KeyboardEvent<HTMLDivElement>,
  ativa: Aba,
  aoMudar: Props["aoMudar"],
) {
  if (evento.key !== "ArrowLeft" && evento.key !== "ArrowRight") return;
  const i = abas.findIndex((a) => a.valor === ativa);
  const passo = evento.key === "ArrowRight" ? 1 : -1;
  const proxima = abas[(i + passo + abas.length) % abas.length]?.valor ?? ativa;
  aoMudar(proxima);
  evento.currentTarget
    .querySelector<HTMLButtonElement>(`[data-aba="${proxima}"]`)
    ?.focus();
}

export function Abas({ ativa, filtros, aoMudar, idDoPainel }: Props) {
  return (
    <div
      role="tablist"
      aria-label="Conversas"
      className="flex min-w-0 gap-4 overflow-x-auto"
      onKeyDown={(evento) => trocarPelaSeta(evento, ativa, aoMudar)}
    >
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
            "-mb-px flex h-9 shrink-0 items-center gap-1.5 border-b-2 text-[13px] focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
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

// o âmbar só na Fila com alguém esperando: é o que exige atenção agora
function Contador({ aba, filtros }: { aba: Aba; filtros: FiltrosDaCaixa }) {
  const contagem = useContagem(filtros);
  if (contagem.data === undefined) return null;
  const total = contagem.data[aba];
  const chama = aba === "fila" && total > 0;
  return (
    <span
      data-atencao={chama ? "" : undefined}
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
