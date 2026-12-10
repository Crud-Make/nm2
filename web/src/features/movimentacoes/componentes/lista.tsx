import { cn } from "cn";
import type { UIEvent } from "react";

import type { components } from "@/api/esquema";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMovimentacoes } from "../api/movimentacoes";
import { formatarCnj, horario } from "../formatacao";

type Movimentacao = components["schemas"]["Movimentacao"];

export interface FiltrosDeMovimentacoes {
  semCliente: boolean;
  leitura?: "naoLidas";
  prazo?: "com";
  aberta?: string;
  aoMudar: (mudanca: { semCliente?: boolean; aberta?: string }) => void;
}

const FOLGA_PARA_CARREGAR = 200;

export function ListaDeMovimentacoes({
  semCliente,
  leitura,
  prazo,
  aberta,
  aoMudar,
}: FiltrosDeMovimentacoes) {
  const consulta = useMovimentacoes({ semCliente, leitura, prazo });
  return (
    <div className="flex h-full flex-col">
      <label className="flex items-center gap-2 px-4 py-3 text-sm">
        <input
          type="checkbox"
          checked={semCliente}
          onChange={(e) => aoMudar({ semCliente: e.target.checked })}
        />
        Só sem cliente
      </label>
      <div className="min-h-0 flex-1">
        <Corpo
          consulta={consulta}
          semCliente={semCliente}
          aberta={aberta}
          aoMudar={aoMudar}
        />
      </div>
    </div>
  );
}

function Corpo({
  consulta,
  semCliente,
  aberta,
  aoMudar,
}: FiltrosDeMovimentacoes & { consulta: ReturnType<typeof useMovimentacoes> }) {
  if (consulta.isPending) return <CarregandoItens />;
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as movimentações."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const itens = consulta.data.pages.flatMap((p) => p.itens);
  if (itens.length === 0) return <Vazia semCliente={semCliente} />;
  return (
    <Itens
      consulta={consulta}
      itens={itens}
      aberta={aberta}
      aoMudar={aoMudar}
    />
  );
}

function Vazia({ semCliente }: { semCliente: boolean }) {
  return semCliente ? (
    <EstadoVazio titulo="Nenhum processo sem cliente">
      Tire o filtro para ver todas as movimentações.
    </EstadoVazio>
  ) : (
    <EstadoVazio titulo="Nenhuma movimentação ainda">
      Quando chegar um e-mail de movimentação de processo, ele aparece aqui.
    </EstadoVazio>
  );
}

interface ItensProps extends Pick<
  FiltrosDeMovimentacoes,
  "aberta" | "aoMudar"
> {
  consulta: ReturnType<typeof useMovimentacoes>;
  itens: Movimentacao[];
}

function Itens({ consulta, itens, aberta, aoMudar }: ItensProps) {
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = consulta;
  const podeCarregar = hasNextPage && !isFetchingNextPage;
  function aoRolar(e: UIEvent<HTMLDivElement>) {
    const { scrollTop, scrollHeight, clientHeight } = e.currentTarget;
    if (
      podeCarregar &&
      scrollHeight - scrollTop - clientHeight < FOLGA_PARA_CARREGAR
    )
      void fetchNextPage();
  }
  return (
    <div className="h-full overflow-y-auto" onScroll={aoRolar}>
      <ul className="space-y-px px-2 py-1">
        {itens.map((m) => (
          <li key={m.id}>
            <Linha
              item={m}
              aberta={m.id === aberta}
              aoAbrir={() => aoMudar({ aberta: m.id })}
            />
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

interface LinhaProps {
  item: Movimentacao;
  aberta: boolean;
  aoAbrir: () => void;
}

function Linha({ item, aberta, aoAbrir }: LinhaProps) {
  const resumo =
    item.assunto ?? item.leitura?.resumoEquipe ?? "Lançada pela equipe";
  return (
    <button
      type="button"
      onClick={aoAbrir}
      aria-current={aberta}
      className={cn(
        "w-full rounded-lg px-3 py-2.5 text-left hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
        aberta && "bg-pairar",
      )}
    >
      <span className="flex items-baseline justify-between gap-2">
        <span className="truncate text-sm font-medium tabular-nums">
          {formatarCnj(item.numeroCnj)}
        </span>
        <time
          dateTime={item.recebidoEm}
          className="shrink-0 text-xs text-muted-foreground"
        >
          {horario(item.recebidoEm)}
        </time>
      </span>
      <span className="mt-0.5 block text-xs">
        {item.cliente === undefined ? (
          <span className="rounded-md bg-atencao-fundo px-2 py-0.5 font-medium text-atencao">
            sem cliente
          </span>
        ) : (
          item.cliente.nome
        )}
      </span>
      <span className="mt-0.5 block truncate text-xs text-muted-foreground">
        {resumo}
      </span>
    </button>
  );
}

function CarregandoItens() {
  return (
    <Carregando rotulo="Carregando movimentações">
      {Array.from({ length: 7 }, (_, i) => (
        <div key={i} className="space-y-2 px-5 py-2.5">
          <Esqueleto className="h-3.5 w-3/5" />
          <Esqueleto className="h-3 w-4/5" />
        </div>
      ))}
    </Carregando>
  );
}
