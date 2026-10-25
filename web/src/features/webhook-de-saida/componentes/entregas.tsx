import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useEntregas, useReenviarEntrega, type EntregaWebhook } from "../api/destinos";
import { dataEHora, rotuloDoEvento, SITUACOES } from "../rotulos";

const COLUNAS =
  "grid gap-x-4 gap-y-0.5 py-2 md:grid-cols-[9rem_8rem_6rem_4rem_3rem_minmax(0,1fr)_7rem] md:items-center";

export function Entregas({ id }: { id: string }) {
  const consulta = useEntregas(id);
  return (
    <section aria-label="Entregas" className="space-y-2">
      <h3 className="text-sm font-semibold">Entregas dos últimos 30 dias</h3>
      {consulta.isPending ? (
        <Carregando rotulo="Lendo as entregas">
          <Esqueleto className="h-24 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler as entregas deste destino."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.pages[0]?.itens.length === 0 ? (
        <EstadoVazio titulo="Nenhuma entrega nos últimos 30 dias" />
      ) : (
        <ListaDeEntregas consulta={consulta} destinoId={id} />
      )}
    </section>
  );
}

function Linha({ entrega: e, destinoId }: { entrega: EntregaWebhook; destinoId: string }) {
  const reenviar = useReenviarEntrega(destinoId);
  const falha = e.status === "falhou" || e.status === "parada";
  return (
    <li className={COLUNAS}>
      <span className="text-muted-foreground tabular-nums">{dataEHora(e.criadaEm)}</span>
      <span>{rotuloDoEvento(e.evento)}</span>
      <span className={falha ? "text-destructive" : undefined}>{SITUACOES[e.status]}</span>
      <span className="tabular-nums">{e.ultimoStatusHttp ?? "—"}</span>
      <span className="tabular-nums">{e.tentativas}</span>
      <span className="truncate text-muted-foreground">
        {reenviar.isError ? "Não foi possível reenviar." : (e.ultimoErro ?? "")}
      </span>
      <Button
        variante="fantasma"
        className="h-8 md:justify-self-end"
        disabled={reenviar.isPending}
        aria-label={`Reenviar entrega de ${dataEHora(e.criadaEm)}`}
        onClick={() => reenviar.mutate(e.id)}
      >
        Reenviar
      </Button>
    </li>
  );
}

function ListaDeEntregas(p: {
  consulta: ReturnType<typeof useEntregas> & { isSuccess: true };
  destinoId: string;
}) {
  const { consulta } = p;
  const id = p.destinoId;
  return (
    <>
      <div aria-hidden className={`${COLUNAS} hidden text-xs text-muted-foreground md:grid`}>
        <span>Quando</span>
        <span>Evento</span>
        <span>Situação</span>
        <span>HTTP</span>
        <span>Tent.</span>
        <span>Erro</span>
        <span />
      </div>
      <ul className="divide-y border-y text-sm">
        {consulta.data.pages.flatMap((pagina) =>
          pagina.itens.map((e) => <Linha key={e.id} entrega={e} destinoId={id} />),
        )}
      </ul>
      {consulta.hasNextPage && (
        <Button
          variante="contorno"
          disabled={consulta.isFetchingNextPage}
          onClick={() => void consulta.fetchNextPage()}
        >
          Ver entregas anteriores
        </Button>
      )}
    </>
  );
}
