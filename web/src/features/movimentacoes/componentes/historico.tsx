import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMovimentacoesPorCiencia } from "../api/ciencia";
import { LinhaDeCiencia } from "./linha-de-ciencia";

// as que já tiveram ciência, com quem deu e quando; desfazer devolve para a fila
export function HistoricoDeCiencia(p: {
  aberta?: string;
  aoAbrir: (id: string) => void;
}) {
  const consulta = useMovimentacoesPorCiencia({ ciencia: "dada" });
  if (consulta.isPending)
    return (
      <Carregando rotulo="Carregando o histórico">
        {Array.from({ length: 5 }, (_, i) => (
          <div key={i} className="space-y-1.5 px-3 py-2">
            <Esqueleto className="h-3.5 w-3/5" />
            <Esqueleto className="h-3 w-2/5" />
          </div>
        ))}
      </Carregando>
    );
  if (consulta.isError)
    return (
      <EstadoErro
        mensagem="Não foi possível carregar o histórico."
        aoTentar={() => void consulta.refetch()}
      />
    );
  const itens = consulta.data.pages.flatMap((pg) => pg.itens);
  if (itens.length === 0)
    return (
      <EstadoVazio titulo="Nenhuma ciência dada ainda">
        Quando alguém der ciência numa movimentação, ela aparece aqui.
      </EstadoVazio>
    );
  return (
    <div className="overflow-hidden rounded-lg border bg-card">
      {itens.map((m) => (
        <LinhaDeCiencia
          key={m.id}
          item={m}
          aberta={m.id === p.aberta}
          aoAbrir={p.aoAbrir}
        />
      ))}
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
  );
}
