import { useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useAtividade, type Filtro, type ItemAtividade } from "../../api/atividade";
import { useEu } from "../../api/comentarios";
import { ComentarioDaTarefa } from "./comentario";
import { Compositor } from "./compositor";
import { dataHora } from "./formato";
import { fraseDoHistorico, type Nomes } from "./historico";
import { useNomes } from "./use-nomes";

const FILTROS: { valor: Filtro; rotulo: string }[] = [
  { valor: "tudo", rotulo: "Tudo" },
  { valor: "comentarios", rotulo: "Comentários" },
  { valor: "historico", rotulo: "Histórico" },
];

const VAZIO: Record<Filtro, string> = {
  tudo: "Nenhum comentário nem mudança nesta tarefa ainda.",
  comentarios: "Nenhum comentário nesta tarefa ainda.",
  historico: "Nenhuma mudança registrada nesta tarefa ainda.",
};

function Filtros({ atual, aoMudar }: { atual: Filtro; aoMudar: (f: Filtro) => void }) {
  return (
    <div role="group" aria-label="Mostrar" className="flex gap-1">
      {FILTROS.map((f) => (
        <Button
          key={f.valor}
          variante={f.valor === atual ? "contorno" : "fantasma"}
          aria-pressed={f.valor === atual}
          className="h-7 px-2 text-xs"
          onClick={() => aoMudar(f.valor)}
        >
          {f.rotulo}
        </Button>
      ))}
    </div>
  );
}

function Item({ item, euId, nomes }: { item: ItemAtividade; euId: string; nomes: Nomes }) {
  const nomeDe = (id: string) => nomes.pessoa(id) ?? "(removido)";
  if (item.comentario !== undefined) {
    return <ComentarioDaTarefa c={item.comentario} euId={euId} nomeDe={nomeDe} />;
  }
  if (item.historico === undefined) return null;
  return (
    <p className="flex items-baseline justify-between gap-3 py-1.5 text-xs text-texto-2">
      <span>{fraseDoHistorico(item.historico, nomes)}</span>
      <span className="shrink-0 text-muted-foreground tabular-nums">{dataHora(item.em)}</span>
    </p>
  );
}

function Esqueletos() {
  return (
    <Carregando rotulo="Carregando a atividade">
      <div className="flex flex-col gap-3 py-2">
        <Esqueleto className="h-4 w-2/3" />
        <Esqueleto className="h-10 w-full" />
        <Esqueleto className="h-4 w-1/2" />
      </div>
    </Carregando>
  );
}

function MaisAntigas({ q }: { q: ReturnType<typeof useAtividade> }) {
  if (q.isFetchNextPageError) {
    return (
      <p role="alert" className="text-center text-xs text-destructive">
        Não foi possível carregar as mais antigas.{" "}
        <button type="button" className="underline" onClick={() => void q.fetchNextPage()}>
          Tentar de novo
        </button>
      </p>
    );
  }
  if (!q.hasNextPage) return null;
  return (
    <Button
      variante="fantasma"
      className="h-8 self-center text-xs"
      disabled={q.isFetchingNextPage}
      onClick={() => void q.fetchNextPage()}
    >
      {q.isFetchingNextPage ? "Carregando…" : "Carregar mais antigas"}
    </Button>
  );
}

function Lista({
  tarefaId,
  listaId,
  filtro,
}: {
  tarefaId: string;
  listaId: string;
  filtro: Filtro;
}) {
  const q = useAtividade(tarefaId, filtro);
  const eu = useEu();
  const nomes = useNomes(listaId);
  if (q.isPending || eu.isPending) return <Esqueletos />;
  if (q.isLoadingError || eu.isLoadingError) {
    const tentar = () => void (q.isLoadingError ? q.refetch() : eu.refetch());
    return (
      <EstadoErro mensagem="Não foi possível carregar a atividade da tarefa." aoTentar={tentar} />
    );
  }
  const itens = q.data.pages.flatMap((p) => p.itens);
  if (itens.length === 0)
    return <p className="py-3 text-sm text-muted-foreground">{VAZIO[filtro]}</p>;
  return (
    <div className="flex flex-col">
      <AvisoDeFalha consulta={q} />
      <ul aria-label="Atividade" className="flex flex-col divide-y">
        {itens.map((item) => (
          <li key={item.comentario?.id ?? item.historico?.id ?? item.em}>
            <Item item={item} euId={eu.data.id} nomes={nomes} />
          </li>
        ))}
      </ul>
      <MaisAntigas q={q} />
    </div>
  );
}

// aba Atividade da tarefa: comentários e histórico juntos, do mais novo para o mais velho (spec 055, itens 15 e 17)
export function AtividadeDaTarefa({ tarefaId, listaId }: { tarefaId: string; listaId: string }) {
  const [filtro, setFiltro] = useState<Filtro>("tudo");
  return (
    <section aria-label="Atividade da tarefa" className="flex flex-col gap-3">
      <Compositor tarefaId={tarefaId} />
      <Filtros atual={filtro} aoMudar={setFiltro} />
      <Lista tarefaId={tarefaId} listaId={listaId} filtro={filtro} />
    </section>
  );
}
