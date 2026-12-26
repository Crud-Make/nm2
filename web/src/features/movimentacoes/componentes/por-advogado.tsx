import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useCienciaEmLote,
  useMovimentacoesPorCiencia,
  usePorAdvogado,
} from "../api/ciencia";
import { LinhaDeCiencia } from "./linha-de-ciencia";

type Grupo = NonNullable<ReturnType<typeof usePorAdvogado>["data"]>["itens"][number];

interface Props {
  aberta?: string;
  aoAbrir: (id: string) => void;
}

// uma coluna por advogado, lado a lado: ninguém rola a fila do colega para chegar na sua (NM ONE)
export function MovimentacoesPorAdvogado({ aberta, aoAbrir }: Props) {
  const [tribunal, setTribunal] = useState("");
  const grupos = usePorAdvogado();
  const todas = useMovimentacoesPorCiencia({ ciencia: "pendente" });
  const tribunais = [
    ...new Set(
      (todas.data?.pages ?? []).flatMap((p) =>
        p.itens.flatMap((m) => m.tribunal ?? []),
      ),
    ),
  ].sort();

  if (grupos.isPending) return <CarregandoColunas />;
  if (grupos.isError)
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as movimentações por advogado."
        aoTentar={() => void grupos.refetch()}
      />
    );
  const comPendentes = grupos.data.itens.filter((g) => g.pendentes > 0);
  if (comPendentes.length === 0)
    return (
      <EstadoVazio titulo="Tudo em dia">
        Nenhuma movimentação esperando ciência. O que chegar dos tribunais
        aparece aqui, separado por advogado.
      </EstadoVazio>
    );
  return (
    <div className="space-y-3">
      <label className="flex items-center gap-2 text-xs text-muted-foreground">
        Tribunal
        <select
          value={tribunal}
          onChange={(e) => setTribunal(e.target.value)}
          className="h-7 rounded-md border border-input bg-card px-2 text-xs"
        >
          <option value="">Todos os tribunais</option>
          {tribunais.map((t) => (
            <option key={t} value={t}>
              {t}
            </option>
          ))}
        </select>
      </label>
      <div className="grid items-start gap-3 md:grid-cols-2 xl:grid-cols-3">
        {comPendentes.map((g) => (
          <Coluna
            key={g.advogado?.id ?? "sem-advogado"}
            grupo={g}
            tribunal={tribunal || undefined}
            aberta={aberta}
            aoAbrir={aoAbrir}
          />
        ))}
      </div>
    </div>
  );
}

interface ColunaProps extends Props {
  grupo: Grupo;
  tribunal?: string;
}

function Coluna({ grupo, tribunal, aberta, aoAbrir }: ColunaProps) {
  const advogadoId = grupo.advogado?.id;
  const consulta = useMovimentacoesPorCiencia({
    ciencia: "pendente",
    advogadoId,
    tribunal,
  });
  const lote = useCienciaEmLote();
  // sem advogado não tem filtro na API: vem a fila toda e fica só quem não tem advogado
  const itens = (consulta.data?.pages ?? [])
    .flatMap((p) => p.itens)
    .filter((m) => advogadoId !== undefined || m.advogado === undefined);
  const plural = (n: number) => (n === 1 ? "pendente" : "pendentes");
  return (
    <section className="min-w-0 overflow-hidden rounded-lg border bg-card">
      <header className="flex h-11 items-center gap-2 border-b px-3">
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-semibold">
            {grupo.advogado?.nome ?? "Sem advogado"}
          </p>
          <p className="text-xs text-muted-foreground tabular-nums">
            {grupo.pendentes} {plural(grupo.pendentes)} de {grupo.total}
          </p>
        </div>
        <Button
          variante="contorno"
          className="h-7 px-2.5 text-xs"
          disabled={lote.isPending || itens.length === 0}
          onClick={() => lote.mutate(itens.map((m) => m.id))}
        >
          {lote.isPending
            ? "Dando ciência…"
            : `Dar ciência nas ${itens.length}`}
        </Button>
      </header>
      {lote.isError && (
        <p role="alert" className="px-3 pt-1.5 text-xs text-destructive">
          Não foi possível dar ciência em lote. Tente de novo.
        </p>
      )}
      <div className="max-h-[520px] overflow-y-auto">
        {consulta.isPending ? (
          <CarregandoLinhas />
        ) : consulta.isError ? (
          <EstadoErro
            mensagem="Não foi possível carregar a fila."
            aoTentar={() => void consulta.refetch()}
          />
        ) : itens.length === 0 ? (
          <p className="px-3 py-4 text-center text-xs text-muted-foreground">
            Nada pendente neste tribunal.
          </p>
        ) : (
          itens.map((m) => (
            <LinhaDeCiencia
              key={m.id}
              item={m}
              aberta={m.id === aberta}
              aoAbrir={aoAbrir}
            />
          ))
        )}
        {consulta.hasNextPage && (
          <div className="p-2 text-center">
            <Button
              variante="fantasma"
              className="h-7 text-xs"
              disabled={consulta.isFetchingNextPage}
              onClick={() => void consulta.fetchNextPage()}
            >
              {consulta.isFetchingNextPage ? "Carregando…" : "Carregar mais"}
            </Button>
          </div>
        )}
      </div>
    </section>
  );
}

function CarregandoLinhas() {
  return (
    <Carregando rotulo="Carregando a fila">
      {Array.from({ length: 4 }, (_, i) => (
        <div key={i} className="space-y-1.5 px-3 py-2">
          <Esqueleto className="h-3.5 w-3/5" />
          <Esqueleto className="h-3 w-2/5" />
        </div>
      ))}
    </Carregando>
  );
}

function CarregandoColunas() {
  return (
    <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
      {Array.from({ length: 2 }, (_, i) => (
        <div key={i} className="rounded-lg border">
          <CarregandoLinhas />
        </div>
      ))}
    </div>
  );
}
