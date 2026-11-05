import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";

import { tamanhoLegivel, urlDoAnexo, type AnexoChat } from "../api/anexos";
import type { MensagemChat } from "../api/mensagens";
import { horaDaMensagem } from "../formatacao";
import { EscolherReacao, Reacoes } from "./reacoes";

export function resumoDaMensagem(m: Pick<MensagemChat, "tipo" | "texto">): string {
  if (m.texto !== "") return m.texto;
  return m.tipo === "audio" ? "Mensagem de voz" : "Arquivo";
}

function Anexo({ a, audio }: { a: AnexoChat; audio: boolean }) {
  const url = urlDoAnexo(a.id);
  if (audio) {
    return (
      <audio
        controls
        preload="none"
        src={url}
        aria-label="Mensagem de voz"
        className="max-w-full"
      />
    );
  }
  if (a.mime.startsWith("image/")) {
    return (
      <a href={url} target="_blank" rel="noreferrer" className="block">
        <img
          src={url}
          alt={a.nomeArquivo}
          loading="lazy"
          className="max-h-64 max-w-full rounded-md"
        />
      </a>
    );
  }
  return (
    <a
      href={url}
      download={a.nomeArquivo}
      className="flex min-w-48 items-center justify-between gap-3 rounded-md border bg-background/60 px-2 py-1.5 text-foreground"
    >
      <span className="truncate text-xs font-medium">{a.nomeArquivo}</span>
      <span className="shrink-0 text-[10px] text-muted-foreground tabular-nums">
        {tamanhoLegivel(a.tamanho)}
      </span>
    </a>
  );
}

// Copiar e responder (itens 13 e 15); "Criar tarefa" fica desligado até o módulo Tarefas chegar
function Acoes(p: { m: MensagemChat; euId: string; aoResponder: () => void }) {
  const [copiado, setCopiado] = useState<boolean>();
  const copiar = () =>
    navigator.clipboard.writeText(p.m.texto).then(
      () => setCopiado(true),
      () => setCopiado(false),
    );
  return (
    <div className="flex flex-wrap items-center gap-0.5 text-muted-foreground">
      <EscolherReacao m={p.m} euId={p.euId} />
      <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={p.aoResponder}>
        Responder
      </Button>
      {p.m.texto !== "" && (
        <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={() => void copiar()}>
          {copiado === true ? "Copiado" : copiado === false ? "Não copiou" : "Copiar"}
        </Button>
      )}
      <Button
        variante="fantasma"
        className="h-7 px-2 text-xs"
        disabled
        title="Disponível quando o módulo de tarefas chegar"
      >
        Criar tarefa
      </Button>
    </div>
  );
}

export function Bolha(p: {
  m: MensagemChat;
  euId: string;
  nomeDe: (id: string) => string;
  aoResponder: () => void;
}) {
  const { m } = p;
  const minha = m.autorId === p.euId;
  const anexos = m.anexos ?? [];
  return (
    <li className={cn("flex flex-col", minha ? "items-end" : "items-start")}>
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
        {anexos.length > 0 && (
          <div className="my-1 space-y-1.5">
            {anexos.map((a) => (
              <Anexo key={a.id} a={a} audio={m.tipo === "audio"} />
            ))}
          </div>
        )}
        {m.texto !== "" && <p className="break-words whitespace-pre-wrap">{m.texto}</p>}
        {m.texto === "" && anexos.length === 0 && <p>{resumoDaMensagem(m)}</p>}
        <p className="mt-0.5 text-right text-[10px] tabular-nums opacity-70">
          {horaDaMensagem(m.criadaEm)}
        </p>
      </div>
      <Reacoes m={m} euId={p.euId} nomeDe={p.nomeDe} />
      <Acoes m={m} euId={p.euId} aoResponder={p.aoResponder} />
    </li>
  );
}
