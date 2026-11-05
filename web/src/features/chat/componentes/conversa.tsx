import { cn } from "cn";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useEquipe, type ConversaChat } from "../api/chat";
import { useMarcarLida, useMensagens, type MensagemChat } from "../api/mensagens";
import { separadorDoDia } from "../formatacao";
import { Bolha } from "./bolha";
import { Composer } from "./composer";
import { Painel } from "./painel";
import { Subtitulo } from "./subtitulo";

interface Props {
  conversa: ConversaChat;
  euId: string;
  aoVoltar: () => void;
}

function Linhas(p: {
  mensagens: MensagemChat[];
  euId: string;
  aoResponder: (m: MensagemChat) => void;
}) {
  const { mensagens } = p;
  const equipe = useEquipe();
  const nomeDe = (id: string) => equipe.data?.find((u) => u.id === id)?.nome ?? "Colaborador";
  return (
    <ul className="space-y-1.5">
      {mensagens.map((m, i) => {
        const dia = separadorDoDia(m.criadaEm);
        const anterior = mensagens[i - 1];
        const novoDia = anterior === undefined || separadorDoDia(anterior.criadaEm) !== dia;
        return [
          novoDia && (
            <li key={`dia-${m.id}`} className="py-2 text-center text-[11px] text-muted-foreground">
              {dia}
            </li>
          ),
          <Bolha
            key={m.id}
            m={m}
            euId={p.euId}
            nomeDe={nomeDe}
            aoResponder={() => p.aoResponder(m)}
          />,
        ];
      })}
    </ul>
  );
}

function Anteriores(p: { ocupado: boolean; aoCarregar: () => void }) {
  return (
    <div className="mb-2 text-center">
      <Button
        variante="contorno"
        className="h-7 text-xs"
        disabled={p.ocupado}
        onClick={p.aoCarregar}
      >
        Carregar anteriores
      </Button>
    </div>
  );
}

function Historico(p: { id: string; euId: string; aoResponder: (m: MensagemChat) => void }) {
  const { id } = p;
  const q = useMensagens(id);
  const fim = useRef<HTMLDivElement>(null);
  const paginas = q.data?.pages;
  const mensagens = paginas ? paginas.toReversed().flatMap((pg) => pg.itens) : [];
  const ultima = mensagens.at(-1)?.id;
  useEffect(() => {
    if (ultima !== undefined) fim.current?.scrollIntoView?.();
  }, [ultima]);
  if (q.isPending) {
    return (
      <Carregando rotulo="Carregando mensagens">
        <div className="space-y-2 p-4">
          <Esqueleto className="h-10 w-2/3" />
          <Esqueleto className="ml-auto h-10 w-1/2" />
        </div>
      </Carregando>
    );
  }
  if (q.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as mensagens. Tente de novo."
        aoTentar={() => void q.refetch()}
      />
    );
  }
  if (mensagens.length === 0) return <EstadoVazio titulo="Nenhuma mensagem ainda" />;
  return (
    <div className="flex-1 overflow-y-auto p-4">
      {q.hasNextPage && (
        <Anteriores ocupado={q.isFetchingNextPage} aoCarregar={() => void q.fetchNextPage()} />
      )}
      <Linhas mensagens={mensagens} euId={p.euId} aoResponder={p.aoResponder} />
      <div ref={fim} />
    </div>
  );
}

// histórico e composer juntos: "Responder" na bolha preenche a citação do composer (item 13)
export function Mensagens({ id, euId }: { id: string; euId: string }) {
  const [resposta, setResposta] = useState<MensagemChat>();
  return (
    <>
      <Historico key={id} id={id} euId={euId} aoResponder={setResposta} />
      <Composer
        key={`e-${id}`}
        id={id}
        resposta={resposta}
        aoLimparResposta={() => setResposta(undefined)}
      />
    </>
  );
}

function Titulo(p: { conversa: ConversaChat; euId: string }) {
  return (
    <div className="min-w-0 flex-1">
      <h2 className="truncate text-sm font-semibold">{p.conversa.nome}</h2>
      <Subtitulo conversa={p.conversa} euId={p.euId} />
    </div>
  );
}

export function Conversa({ conversa, euId, aoVoltar }: Props) {
  const lida = useMarcarLida();
  const marcar = lida.mutate;
  const [detalhes, setDetalhes] = useState(false);
  // O StrictMode roda o efeito duas vezes na montagem; a ref (preservada entre as duas
  // execuções) garante um POST .../lida por abertura da conversa.
  const marcada = useRef<string | null>(null);
  useEffect(() => {
    if (marcada.current === conversa.id) return;
    marcada.current = conversa.id;
    marcar(conversa.id);
  }, [conversa.id, marcar]);
  return (
    <div className="flex min-h-0 min-w-0 flex-1">
      <section
        aria-label={conversa.nome}
        className={cn("min-h-0 min-w-0 flex-1 flex-col", detalhes ? "hidden md:flex" : "flex")}
      >
        <header className="flex items-center gap-2 border-b px-4 py-3">
          <Button variante="contorno" className="h-7 text-xs md:hidden" onClick={aoVoltar}>
            Voltar
          </Button>
          <Titulo conversa={conversa} euId={euId} />
          <Button
            variante="contorno"
            className="h-7 text-xs"
            aria-expanded={detalhes}
            onClick={() => setDetalhes((d) => !d)}
          >
            Detalhes
          </Button>
        </header>
        <Mensagens key={conversa.id} id={conversa.id} euId={euId} />
      </section>
      {detalhes && <Painel key={conversa.id} conversa={conversa} euId={euId} aoFechar={aoVoltar} />}
    </div>
  );
}
