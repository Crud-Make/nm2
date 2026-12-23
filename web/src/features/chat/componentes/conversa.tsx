import { cn } from "cn";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useEquipe, type ConversaChat } from "../api/chat";
import {
  useMarcarLida,
  useMensagens,
  type MensagemChat,
} from "../api/mensagens";
import { horaDaMensagem, separadorDoDia } from "../formatacao";
import {
  filtrarPorTexto,
  intercalar,
  rotuloDoDia,
  type EventoDaPasta,
} from "../linha-do-tempo";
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
  eventos: EventoDaPasta[] | undefined;
  euId: string;
  aoResponder: (m: MensagemChat) => void;
  plana?: boolean;
}) {
  const equipe = useEquipe();
  const nomeDe = (id: string) =>
    equipe.data?.find((u) => u.id === id)?.nome ?? "Colaborador";
  // na pasta, "sexta-feira, 15 de maio" e as mudanças intercaladas (spec 074, item 8); no chat, "Hoje"/"Ontem"
  const itens = intercalar(
    p.mensagens,
    p.eventos ?? [],
    p.eventos ? rotuloDoDia : separadorDoDia,
  );
  return (
    <ul className={p.plana ? "space-y-0.5" : "space-y-1.5"}>
      {itens.map((it) => {
        if (it.tipo === "dia") {
          return (
            <li
              key={it.chave}
              className="py-2 text-center text-[11px] text-muted-foreground"
            >
              {/* na pasta, o dia numa pílula centralizada, como a referência (spec 074) */}
              <span
                className={cn(
                  p.plana && "rounded-full border bg-card px-2.5 py-0.5",
                )}
              >
                {it.rotulo}
              </span>
            </li>
          );
        }
        if (it.tipo === "evento") {
          return (
            <li
              key={it.chave}
              className="py-1 text-center text-[11px] text-muted-foreground"
            >
              {it.e.texto} ·{" "}
              <span className="tabular-nums">
                {horaDaMensagem(it.e.quando)}
              </span>
            </li>
          );
        }
        return (
          <Bolha
            key={it.chave}
            m={it.m}
            euId={p.euId}
            nomeDe={nomeDe}
            aoResponder={() => p.aoResponder(it.m)}
            plana={p.plana}
          />
        );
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

interface Extras {
  eventos?: EventoDaPasta[];
  busca?: string;
  // na pasta: mensagens sem balão e a caixa de escrever com a barra de ícones (spec 074)
  plana?: boolean;
}

function Historico(
  p: Extras & {
    id: string;
    euId: string;
    aoResponder: (m: MensagemChat) => void;
  },
) {
  const { id } = p;
  const q = useMensagens(id);
  const fim = useRef<HTMLDivElement>(null);
  const paginas = q.data?.pages;
  const todas = paginas ? paginas.toReversed().flatMap((pg) => pg.itens) : [];
  const mensagens = filtrarPorTexto(todas, p.busca ?? "");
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
  if (todas.length === 0 && !p.eventos?.length)
    return <EstadoVazio titulo="Nenhuma mensagem ainda" />;
  if (mensagens.length === 0 && todas.length > 0)
    return <EstadoVazio titulo="Nenhuma mensagem com esse texto" />;
  return (
    <div className="flex-1 overflow-y-auto p-4">
      {q.hasNextPage && (
        <Anteriores
          ocupado={q.isFetchingNextPage}
          aoCarregar={() => void q.fetchNextPage()}
        />
      )}
      <Linhas
        mensagens={mensagens}
        eventos={p.busca ? undefined : p.eventos}
        euId={p.euId}
        aoResponder={p.aoResponder}
        plana={p.plana}
      />
      <div ref={fim} />
    </div>
  );
}

// histórico e composer juntos: "Responder" na bolha preenche a citação do composer (item 13)
export function Mensagens({
  id,
  euId,
  ...extras
}: Extras & { id: string; euId: string }) {
  const [resposta, setResposta] = useState<MensagemChat>();
  return (
    <>
      <Historico
        key={id}
        id={id}
        euId={euId}
        aoResponder={setResposta}
        {...extras}
      />
      <Composer
        key={`e-${id}`}
        id={id}
        euId={euId}
        resposta={resposta}
        aoLimparResposta={() => setResposta(undefined)}
        plana={extras.plana}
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
        className={cn(
          "min-h-0 min-w-0 flex-1 flex-col",
          detalhes ? "hidden md:flex" : "flex",
        )}
      >
        <header className="flex items-center gap-2 border-b px-4 py-2">
          <Button
            variante="contorno"
            tamanho="compacto"
            className="md:hidden"
            onClick={aoVoltar}
          >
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
      {detalhes && (
        <Painel
          key={conversa.id}
          conversa={conversa}
          euId={euId}
          aoFechar={aoVoltar}
        />
      )}
    </div>
  );
}
