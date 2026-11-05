import { cn } from "cn";
import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import type { ConversaChat } from "../api/chat";
import { useEnviarTexto, useMarcarLida, useMensagens, type MensagemChat } from "../api/mensagens";
import { useAvisarDigitando } from "../api/presenca";
import { horaDaMensagem, separadorDoDia, textoDoErro } from "../formatacao";
import { Painel } from "./painel";
import { Subtitulo } from "./subtitulo";

interface Props {
  conversa: ConversaChat;
  euId: string;
  aoVoltar: () => void;
}

function Balao({ m, minha }: { m: MensagemChat; minha: boolean }) {
  return (
    <li className={cn("flex", minha ? "justify-end" : "justify-start")}>
      <div
        className={cn(
          "max-w-[75%] rounded-lg px-3 py-2 text-sm",
          minha ? "bg-primary text-primary-foreground" : "bg-muted",
        )}
      >
        {!minha && <p className="text-xs font-medium">{m.autorNome ?? "Colaborador"}</p>}
        {m.respostaA && (
          <p className="mb-1 border-l-2 pl-2 text-xs opacity-80">{m.respostaA.texto}</p>
        )}
        <p className="break-words whitespace-pre-wrap">
          {m.tipo === "texto" ? m.texto : m.tipo === "audio" ? "Mensagem de voz" : "Arquivo"}
        </p>
        <p className="mt-0.5 text-right text-[10px] tabular-nums opacity-70">
          {horaDaMensagem(m.criadaEm)}
        </p>
      </div>
    </li>
  );
}

function Linhas({ mensagens, euId }: { mensagens: MensagemChat[]; euId: string }) {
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
          <Balao key={m.id} m={m} minha={m.autorId === euId} />,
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

export function Historico({ id, euId }: { id: string; euId: string }) {
  const q = useMensagens(id);
  const fim = useRef<HTMLDivElement>(null);
  const paginas = q.data?.pages;
  const mensagens = paginas ? paginas.toReversed().flatMap((p) => p.itens) : [];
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
      <Linhas mensagens={mensagens} euId={euId} />
      <div ref={fim} />
    </div>
  );
}

function useEscrever(id: string) {
  const [texto, setTexto] = useState("");
  const enviar = useEnviarTexto(id);
  const avisar = useAvisarDigitando(id);
  // o mesmo texto reenviado depois de falha leva o mesmo idCliente: o servidor não duplica
  const pendente = useRef<{ texto: string; idCliente: string }>(undefined);
  function mandar() {
    const limpo = texto.trim();
    if (limpo === "" || enviar.isPending) return;
    if (pendente.current?.texto !== limpo) {
      pendente.current = { texto: limpo, idCliente: crypto.randomUUID() };
    }
    enviar.mutate(pendente.current, {
      onSuccess: () => {
        pendente.current = undefined;
        setTexto("");
      },
    });
  }
  function aoTeclar(e: KeyboardEvent<HTMLTextAreaElement>) {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      mandar();
    }
  }
  function aoEnviar(e: FormEvent) {
    e.preventDefault();
    mandar();
  }
  function escrever(novo: string) {
    setTexto(novo);
    if (novo.trim() !== "") avisar();
  }
  return { texto, escrever, enviar, aoTeclar, aoEnviar };
}

export function Escrever({ id }: { id: string }) {
  const { texto, escrever, enviar, aoTeclar, aoEnviar } = useEscrever(id);
  return (
    <form onSubmit={aoEnviar} className="border-t p-3">
      {enviar.isError && (
        <p role="alert" className="mb-2 text-xs text-destructive">
          {textoDoErro(enviar.error, "A mensagem não foi enviada. Tente de novo.")}
        </p>
      )}
      <div className="flex items-end gap-2">
        <textarea
          aria-label="Mensagem"
          rows={1}
          maxLength={4000}
          value={texto}
          onChange={(e) => escrever(e.target.value)}
          onKeyDown={aoTeclar}
          placeholder="Escreva uma mensagem..."
          className="max-h-32 min-h-9 flex-1 resize-none rounded-md border bg-background px-3 py-2 text-sm"
        />
        <Button type="submit" className="h-9" disabled={texto.trim() === "" || enviar.isPending}>
          Enviar mensagem
        </Button>
      </div>
    </form>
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
        <Historico key={conversa.id} id={conversa.id} euId={euId} />
        <Escrever key={`e-${conversa.id}`} id={conversa.id} />
      </section>
      {detalhes && <Painel key={conversa.id} conversa={conversa} euId={euId} aoFechar={aoVoltar} />}
    </div>
  );
}
