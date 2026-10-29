import { cn } from "cn";
import type { UIEvent } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useProcessos, type FiltrosDaLista } from "../api/processos";
import { DIAS_PARA_PARADO, dataBr, formatarCnj, rotuloDaSituacao } from "../formatacao";
import type { Processo } from "../tipos";

const FOLGA_PARA_CARREGAR = 200;

interface Props {
  filtros: FiltrosDaLista;
  aberto?: string;
  aoAbrir: (id: string) => void;
}

export function ListaDeProcessos({ filtros, aberto, aoAbrir }: Props) {
  const consulta = useProcessos(filtros);
  if (consulta.isPending) return <CarregandoLinhas />;
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os processos."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const itens = consulta.data.pages.flatMap((p) => p.itens);
  if (itens.length === 0) return <Vazia filtrada={Object.values(filtros).some(Boolean)} />;
  return <Itens consulta={consulta} itens={itens} aberto={aberto} aoAbrir={aoAbrir} />;
}

interface ItensProps extends Pick<Props, "aberto" | "aoAbrir"> {
  consulta: ReturnType<typeof useProcessos>;
  itens: Processo[];
}

function Itens({ consulta, itens, aberto, aoAbrir }: ItensProps) {
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = consulta;
  const podeCarregar = hasNextPage && !isFetchingNextPage;
  function aoRolar(e: UIEvent<HTMLDivElement>) {
    const { scrollTop, scrollHeight, clientHeight } = e.currentTarget;
    if (podeCarregar && scrollHeight - scrollTop - clientHeight < FOLGA_PARA_CARREGAR)
      void fetchNextPage();
  }
  return (
    <div className="h-full overflow-y-auto" onScroll={aoRolar}>
      <ul className="divide-y">
        {itens.map((p) => (
          <li key={p.id}>
            <Linha processo={p} aberto={p.id === aberto} aoAbrir={() => aoAbrir(p.id)} />
          </li>
        ))}
      </ul>
      {hasNextPage && (
        <div className="p-3 text-center">
          <Button
            variante="fantasma"
            className="h-8"
            disabled={!podeCarregar}
            onClick={() => void fetchNextPage()}
          >
            {podeCarregar ? "Carregar mais" : "Carregando…"}
          </Button>
        </div>
      )}
    </div>
  );
}

function Vazia({ filtrada }: { filtrada: boolean }) {
  return filtrada ? (
    <EstadoVazio titulo="Nenhum processo com estes filtros">
      Tire um filtro para ver os outros processos.
    </EstadoVazio>
  ) : (
    <EstadoVazio titulo="Nenhum processo cadastrado">
      Os processos chegam pelo e-mail de movimentação ou pelo botão Cadastrar processo.
    </EstadoVazio>
  );
}

function Linha({
  processo: p,
  aberto,
  aoAbrir,
}: {
  processo: Processo;
  aberto: boolean;
  aoAbrir: () => void;
}) {
  return (
    <button
      type="button"
      onClick={aoAbrir}
      aria-current={aberto}
      className={cn(
        "w-full px-4 py-3 text-left hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset",
        aberto && "bg-muted",
      )}
    >
      <span className="flex items-baseline justify-between gap-2">
        <span className="truncate text-sm font-medium tabular-nums">
          {formatarCnj(p.numeroCnj)}
        </span>
        <span className="shrink-0 text-xs text-muted-foreground">
          {rotuloDaSituacao(p.situacao)}
        </span>
      </span>
      <span className="mt-1 flex items-baseline justify-between gap-2 text-xs">
        <Cliente nome={p.cliente?.nome} />
        <span className="shrink-0 text-muted-foreground">
          {p.tribunal ?? "tribunal não identificado"}
        </span>
      </span>
      <Andamento processo={p} />
    </button>
  );
}

function Cliente({ nome }: { nome?: string }) {
  if (nome !== undefined) return <span className="truncate">{nome}</span>;
  return (
    <span className="rounded-md bg-atencao-fundo px-2 py-0.5 font-medium text-atencao">
      sem cliente
    </span>
  );
}

function Andamento({ processo: p }: { processo: Processo }) {
  const parado =
    p.situacao === "ativo" && p.diasParado !== undefined && p.diasParado > DIAS_PARA_PARADO;
  return (
    <span className="mt-1 flex flex-wrap gap-x-3 text-xs text-muted-foreground tabular-nums">
      <span>
        Última mov.: {p.ultimaMovimentacao === undefined ? "nenhuma" : dataBr(p.ultimaMovimentacao)}
      </span>
      {p.diasParado !== undefined && (
        <span className={cn(parado && "font-medium text-atencao")}>
          {p.diasParado === 1 ? "1 dia parado" : `${p.diasParado} dias parado`}
        </span>
      )}
      {p.proximoPrazo !== undefined && <span>Prazo: {dataBr(p.proximoPrazo)}</span>}
    </span>
  );
}

function CarregandoLinhas() {
  return (
    <Carregando rotulo="Carregando processos">
      {Array.from({ length: 8 }, (_, i) => (
        <div key={i} className="space-y-2 border-b px-4 py-3">
          <Esqueleto className="h-3.5 w-3/5" />
          <Esqueleto className="h-3 w-2/5" />
          <Esqueleto className="h-3 w-4/5" />
        </div>
      ))}
    </Carregando>
  );
}
