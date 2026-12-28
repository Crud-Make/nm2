import { useRef, useState, type FormEvent, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useEquipe } from "../../api/arvore";
import { useEu } from "../../api/comentarios";
import { useComentarNoPainel, useComentariosDoPainel } from "../../api/comentarios-painel";
import type { CardPainel } from "../../api/paineis";
import { CampoComMencao } from "../atividade/campo-com-mencao";
import { falha } from "../atividade/formato";
import { mencionadosNoTexto } from "../atividade/mencao";
import { alturaDe } from "./cards";
import { ComentarioNoPainel } from "./comentario-do-painel";
import { Moldura } from "./moldura";

interface Props {
  card: CardPainel;
  visId: string;
  edicao?: ReactNode;
}

// a lista cresce com a altura do card; o campo de escrever fica sempre embaixo
const ALTURA_DA_LISTA: Record<number, string> = {
  1: "max-h-28",
  2: "max-h-72",
  3: "max-h-[30rem]",
};

export function CardDiscussao({ card, visId, edicao }: Props) {
  const comentarios = useComentariosDoPainel(visId);
  return (
    <Moldura
      card={card}
      edicao={edicao}
      atualizar={{
        aoAtualizar: () => void comentarios.refetch(),
        atualizando: comentarios.isFetching,
      }}
    >
      <div className="flex h-full flex-col gap-2">
        <div className={`min-h-0 flex-1 overflow-y-auto ${ALTURA_DA_LISTA[alturaDe(card)] ?? ""}`}>
          <Lista titulo={card.titulo} comentarios={comentarios} />
        </div>
        <Escrever visId={visId} />
      </div>
    </Moldura>
  );
}

function Lista(p: { titulo: string; comentarios: ReturnType<typeof useComentariosDoPainel> }) {
  const { comentarios } = p;
  const eu = useEu();
  if (comentarios.isPending) {
    return (
      <Carregando rotulo={`Carregando ${p.titulo}`}>
        <Esqueleto className="h-16 w-full" />
      </Carregando>
    );
  }
  if (comentarios.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a discussão."
        aoTentar={() => void comentarios.refetch()}
      />
    );
  }
  const itens = comentarios.data.pages.flat();
  if (itens.length === 0) return <EstadoVazio titulo="Ninguém comentou neste painel ainda" />;
  return (
    <>
      <AvisoDeFalha consulta={comentarios} />
      <ul aria-label="Comentários do painel" className="flex flex-col divide-y">
        {itens.map((c) => (
          <ComentarioNoPainel key={c.id} c={c} meu={c.autor?.id === eu.data?.id} />
        ))}
      </ul>
      {comentarios.hasNextPage && (
        <Button
          variante="fantasma"
          className="h-7 px-2 text-xs"
          disabled={comentarios.isFetchingNextPage}
          onClick={() => void comentarios.fetchNextPage()}
        >
          {comentarios.isFetchingNextPage ? "Carregando…" : "Carregar mais comentários"}
        </Button>
      )}
    </>
  );
}

// o mesmo rascunho reenviado depois de falha leva a mesma chave: o servidor não duplica
function useRascunhoDoPainel(visId: string) {
  const [texto, setTexto] = useState("");
  const [ids, setIds] = useState<string[]>([]);
  const chave = useRef(crypto.randomUUID());
  const comentar = useComentarNoPainel(visId);
  const equipe = useEquipe();
  const limpar = () => {
    chave.current = crypto.randomUUID();
    setTexto("");
    setIds([]);
  };
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    const limpo = texto.trim();
    if (limpo === "" || comentar.isPending) return;
    const corpo = { texto: limpo, mencionados: mencionadosNoTexto(limpo, ids, equipe.data ?? []) };
    comentar.mutate({ corpo, chave: chave.current }, { onSuccess: limpar });
  };
  const mencionar = (id: string) => setIds((a) => (a.includes(id) ? a : [...a, id]));
  return { texto, setTexto, mencionar, enviar, comentar };
}

function Escrever({ visId }: { visId: string }) {
  const { texto, setTexto, mencionar, enviar, comentar } = useRascunhoDoPainel(visId);
  return (
    <form onSubmit={enviar} className="flex flex-col gap-2 border-t pt-2">
      <CampoComMencao
        rotulo="Comentário no painel"
        valor={texto}
        aoMudar={setTexto}
        aoMencionar={mencionar}
        placeholder="Escreva um comentário; @ menciona alguém da equipe"
      />
      <Button
        type="submit"
        className="h-8 self-end"
        disabled={texto.trim() === "" || comentar.isPending}
      >
        {comentar.isPending ? "Enviando…" : "Comentar"}
      </Button>
      {comentar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {falha(comentar.error, "O comentário não foi enviado. Tente de novo.")}
        </p>
      )}
    </form>
  );
}
