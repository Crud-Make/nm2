import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { TIPOS, useIndicadores, type Indicador } from "../api/origem";
import { formatarDia } from "../rotulos";

function Linha({ i, aoAbrir }: { i: Indicador; aoAbrir?: (contatoId: string) => void }) {
  const id = i.indicadorContatoId;
  // indicador só com nome livre não abre nada (spec 037-C)
  const abre = aoAbrir !== undefined && id !== undefined && id !== null;
  return (
    <li className="flex flex-wrap items-center justify-between gap-2 px-3 py-1.5">
      <div className="min-w-0">
        {abre ? (
          <button
            type="button"
            onClick={() => aoAbrir(id)}
            className="truncate text-left text-sm underline-offset-2 hover:underline"
          >
            {i.nome}
          </button>
        ) : (
          <p className="truncate text-sm">{i.nome}</p>
        )}
        <p className="text-xs text-muted-foreground">{TIPOS[i.tipoIndicador]}</p>
      </div>
      <p className="text-xs text-muted-foreground tabular-nums">
        <span className="text-sm font-semibold text-foreground">{i.indicacoes}</span>{" "}
        {i.indicacoes === 1 ? "indicação" : "indicações"} · {i.fecharam} fecharam · última em{" "}
        {formatarDia(i.ultima)}
      </p>
    </li>
  );
}

// "Quem indica o escritório": último ano, do maior para o menor (spec 037-A, item 8)
export function PainelIndicacoes(p: { aoAbrirContato?: (contatoId: string) => void }) {
  const ranking = useIndicadores();
  if (ranking.isPending) {
    return (
      <Carregando rotulo="Carregando indicações">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (ranking.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler quem indica o escritório."
        aoTentar={() => void ranking.refetch()}
      />
    );
  }
  if (ranking.data.itens.length === 0) {
    return <EstadoVazio titulo="Nenhuma indicação registrada ainda." />;
  }
  return (
    <section className="space-y-2">
      <h2 className="text-sm font-semibold">Quem indica o escritório</h2>
      <p className="text-xs text-muted-foreground">Último ano</p>
      <ol className="divide-y rounded-md border">
        {ranking.data.itens.map((i) => (
          <Linha
            key={`${i.indicadorContatoId ?? i.nome}-${i.tipoIndicador}`}
            i={i}
            aoAbrir={p.aoAbrirContato}
          />
        ))}
      </ol>
    </section>
  );
}
