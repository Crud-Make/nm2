import { cn } from "cn";
import { useState, type UIEvent } from "react";

import type { components } from "@/api/esquema";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useCaixasDeEmail, useMovimentacoes } from "../api/movimentacoes";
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
  const [caixaId, setCaixaId] = useState("");
  const consulta = useMovimentacoes({ semCliente, leitura, prazo, caixaId: caixaId || undefined });
  const caixas = useCaixasDeEmail();
  return (
    <div className="flex h-full flex-col">
      <div className="flex flex-wrap items-center gap-3 border-b px-3 py-1.5 text-sm">
        <label className="flex items-center gap-2">
          <input
            type="checkbox"
            checked={semCliente}
            onChange={(e) => aoMudar({ semCliente: e.target.checked })}
          />
          Só sem cliente
        </label>
        {(caixas.data ?? []).length > 0 && (
          <select
            aria-label="Filtrar por caixa de e-mail"
            value={caixaId}
            onChange={(e) => setCaixaId(e.target.value)}
            className="h-7 min-w-0 rounded-md border border-input bg-card px-2 text-xs"
          >
            <option value="">Todas as caixas</option>
            {(caixas.data ?? []).map((c) => (
              <option key={c.id} value={c.id}>{c.nome}</option>
            ))}
          </select>
        )}
      </div>
      <div className="min-h-0 flex-1">
        <Corpo consulta={consulta} semCliente={semCliente} aberta={aberta} aoMudar={aoMudar} />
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
  return <Itens consulta={consulta} itens={itens} aberta={aberta} aoMudar={aoMudar} />;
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

interface ItensProps extends Pick<FiltrosDeMovimentacoes, "aberta" | "aoMudar"> {
  consulta: ReturnType<typeof useMovimentacoes>;
  itens: Movimentacao[];
}

function Itens({ consulta, itens, aberta, aoMudar }: ItensProps) {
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
        {itens.map((m) => (
          <li key={m.id}>
            <Linha item={m} aberta={m.id === aberta} aoAbrir={() => aoMudar({ aberta: m.id })} />
          </li>
        ))}
      </ul>
      {hasNextPage && (
        <div className="p-2 text-center">
          <Button
            variante="fantasma"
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

// duas linhas curtas (spec 098): número e hora; cliente, resumo e caixa numa só linha
function Linha({ item, aberta, aoAbrir }: LinhaProps) {
  const resumo = item.assunto ?? item.leitura?.resumoEquipe ?? "Lançada pela equipe";
  return (
    <button
      type="button"
      onClick={aoAbrir}
      aria-current={aberta}
      className={cn(
        "block w-full px-3 py-1.5 text-left hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset",
        aberta && "bg-pairar",
      )}
    >
      <span className="flex items-baseline justify-between gap-2">
        <span className="truncate text-sm font-medium tabular-nums">
          {formatarCnj(item.numeroCnj)}
        </span>
        <time dateTime={item.recebidoEm} className="shrink-0 text-xs text-muted-foreground">
          {horario(item.recebidoEm)}
        </time>
      </span>
      <span className="flex items-baseline gap-1.5 text-xs">
        {item.cliente === undefined ? (
          <span className="shrink-0 rounded bg-atencao-fundo px-1.5 font-medium text-atencao">
            sem cliente
          </span>
        ) : (
          <span className="max-w-[45%] shrink-0 truncate uppercase">{item.cliente.nome}</span>
        )}
        <span className="min-w-0 truncate text-muted-foreground" title={resumo}>
          {resumo}
          {item.caixa !== undefined && <> · chegou por {item.caixa.nome}</>}
        </span>
      </span>
    </button>
  );
}

function CarregandoItens() {
  return (
    <Carregando rotulo="Carregando movimentações">
      {Array.from({ length: 10 }, (_, i) => (
        <div key={i} className="space-y-1.5 px-3 py-2">
          <Esqueleto className="h-3.5 w-3/5" />
          <Esqueleto className="h-3 w-4/5" />
        </div>
      ))}
    </Carregando>
  );
}
