import { cn } from "cn";

import { DIAS_PARA_PARADO, dataBr, formatarCnj, rotuloDaSituacao } from "../formatacao";
import type { Processo } from "../tipos";

// lista densa (spec 098): uma linha de 38 px, colunas fixas; com a ficha aberta a lista
// fica estreita e só número, cliente e data aparecem (o resto vai no title)
const COR_DA_SITUACAO: Record<Processo["situacao"], string> = {
  ativo: "bg-primary",
  suspenso: "bg-atencao",
  arquivado: "bg-muted-foreground/50",
};

export function CabecalhoDaLista() {
  return (
    <div className="sticky top-0 z-10 hidden h-8 items-center gap-3 border-b bg-card px-3 text-xs text-muted-foreground @3xl:flex">
      <span className="w-2" />
      <span className="w-52">Processo</span>
      <span className="min-w-0 flex-1">Cliente</span>
      <span className="w-40">Tribunal</span>
      <span className="w-52">Andamento</span>
      <span className="w-24 text-right">Última mov.</span>
      <span className="w-16 text-right">Situação</span>
    </div>
  );
}

export function LinhaDoProcesso(p: { processo: Processo; aberto: boolean; aoAbrir: () => void }) {
  const { processo } = p;
  const cnj = formatarCnj(processo.numeroCnj);
  const ultima =
    processo.ultimaMovimentacao === undefined ? "nenhuma" : dataBr(processo.ultimaMovimentacao);
  return (
    <button
      type="button"
      onClick={p.aoAbrir}
      aria-current={p.aberto}
      title={`${cnj} · ${processo.cliente?.nome ?? "sem cliente"} · ${processo.tribunal ?? "tribunal não identificado"} · Última mov.: ${ultima}`}
      className={cn(
        "flex h-[38px] w-full items-center gap-3 px-3 text-left text-sm hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset",
        p.aberto && "bg-muted",
      )}
    >
      <span
        aria-hidden
        className={cn("size-2 shrink-0 rounded-full", COR_DA_SITUACAO[processo.situacao])}
      />
      <span className="w-52 shrink-0 truncate font-medium tabular-nums">{cnj}</span>
      <Cliente nome={processo.cliente?.nome} />
      <span className="hidden w-40 shrink-0 truncate text-xs text-muted-foreground @3xl:block">
        {processo.tribunal ?? "tribunal não identificado"}
      </span>
      <Andamento processo={processo} />
      <span className="w-20 shrink-0 text-right text-xs text-muted-foreground tabular-nums @3xl:w-24">
        {ultima}
      </span>
      <span className="hidden w-16 shrink-0 text-right text-xs text-muted-foreground @3xl:block">
        {rotuloDaSituacao(processo.situacao)}
      </span>
    </button>
  );
}

function Cliente({ nome }: { nome?: string }) {
  if (nome !== undefined) return <span className="min-w-0 flex-1 truncate uppercase">{nome}</span>;
  return (
    <span className="min-w-0 flex-1 truncate">
      <span className="rounded bg-atencao-fundo px-1.5 py-0.5 text-xs font-medium text-atencao">
        sem cliente
      </span>
    </span>
  );
}

function Andamento({ processo: p }: { processo: Processo }) {
  const parado =
    p.situacao === "ativo" && p.diasParado !== undefined && p.diasParado > DIAS_PARA_PARADO;
  return (
    <span className="hidden w-52 shrink-0 items-center gap-1.5 overflow-hidden text-xs whitespace-nowrap text-muted-foreground tabular-nums @3xl:flex">
      {p.diasParado !== undefined && (
        <span
          className={cn(
            "rounded border px-1.5 py-px",
            parado && "border-transparent bg-atencao-fundo font-medium text-atencao",
          )}
        >
          {p.diasParado === 1 ? "1 dia parado" : `${p.diasParado} dias parado`}
        </span>
      )}
      {p.proximoPrazo !== undefined && (
        <span className="rounded border px-1.5 py-px text-foreground">
          Prazo: {dataBr(p.proximoPrazo)}
        </span>
      )}
    </span>
  );
}
