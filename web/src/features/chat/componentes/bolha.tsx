import { cn } from "cn";
import { useState } from "react";
import { DesfazerDaMensagem } from "./agente/painel-do-caco";

import { Button } from "@/ui/button";

import { tamanhoLegivel, urlDoAnexo, type AnexoChat } from "../api/anexos";
import type { MensagemChat } from "../api/mensagens";
import { horaDaMensagem, iniciais } from "../formatacao";
import { IconeChat, type NomeDoIconeChat } from "./icones";
import { EscolherReacao, Reacoes } from "./reacoes";

export function resumoDaMensagem(
  m: Pick<MensagemChat, "tipo" | "texto">,
): string {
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

function AcaoCompacta(p: {
  icone: NomeDoIconeChat;
  rotulo: string;
  titulo?: string;
  desligada?: boolean;
  aoClicar?: () => void;
}) {
  return (
    <button
      type="button"
      aria-label={p.rotulo}
      title={p.titulo ?? p.rotulo}
      disabled={p.desligada}
      onClick={p.aoClicar}
      className="grid size-7 place-items-center rounded-md hover:bg-pairar hover:text-foreground disabled:opacity-40 disabled:hover:bg-transparent"
    >
      <IconeChat nome={p.icone} classe="size-3.5" />
    </button>
  );
}

// Copiar e responder (itens 13 e 15); "Criar tarefa" fica desligado até o módulo Tarefas chegar.
// compacta: ícones pequenos, para a mensagem da pasta (spec 074)
function Acoes(p: {
  m: MensagemChat;
  euId: string;
  aoResponder: () => void;
  compacta?: boolean;
}) {
  const [copiado, setCopiado] = useState<boolean>();
  const copiar = () =>
    navigator.clipboard.writeText(p.m.texto).then(
      () => setCopiado(true),
      () => setCopiado(false),
    );
  const rotuloCopiar =
    copiado === true ? "Copiado" : copiado === false ? "Não copiou" : "Copiar";
  const tarefa = "Disponível quando o módulo de tarefas chegar";
  if (p.compacta) {
    return (
      <div className="flex items-center gap-0.5 rounded-md border bg-card p-0.5 text-muted-foreground shadow-flutuante">
        <EscolherReacao m={p.m} euId={p.euId} compacta />
        <AcaoCompacta
          icone="responder"
          rotulo="Responder"
          aoClicar={p.aoResponder}
        />
        {p.m.texto !== "" && (
          <AcaoCompacta
            icone={copiado === true ? "ok" : "copiar"}
            rotulo={rotuloCopiar}
            aoClicar={() => void copiar()}
          />
        )}
        <AcaoCompacta
          icone="tarefa"
          rotulo="Criar tarefa"
          titulo={tarefa}
          desligada
        />
      </div>
    );
  }
  return (
    <div className="flex flex-wrap items-center gap-0.5 text-muted-foreground">
      <EscolherReacao m={p.m} euId={p.euId} />
      <Button
        variante="fantasma"
        className="h-7 px-2 text-xs"
        onClick={p.aoResponder}
      >
        Responder
      </Button>
      {p.m.texto !== "" && (
        <Button
          variante="fantasma"
          className="h-7 px-2 text-xs"
          onClick={() => void copiar()}
        >
          {rotuloCopiar}
        </Button>
      )}
      <Button
        variante="fantasma"
        className="h-7 px-2 text-xs"
        disabled
        title={tarefa}
      >
        Criar tarefa
      </Button>
    </div>
  );
}

// @menção em cor de destaque no texto da mensagem da pasta
function TextoComMencoes({ texto }: { texto: string }) {
  const partes = texto.split(/(@[\p{L}\p{N}_.-]+)/u);
  return (
    <p className="break-words whitespace-pre-wrap">
      {partes.map((parte, i) =>
        i % 2 === 1 ? (
          <span key={i} className="font-medium text-primary">
            {parte}
          </span>
        ) : (
          parte
        ),
      )}
    </p>
  );
}

function Conteudo({ m, anexos }: { m: MensagemChat; anexos: AnexoChat[] }) {
  return (
    <>
      {anexos.length > 0 && (
        <div className="my-1 space-y-1.5">
          {anexos.map((a) => (
            <Anexo key={a.id} a={a} audio={m.tipo === "audio"} />
          ))}
        </div>
      )}
      {m.texto === "" && anexos.length === 0 && <p>{resumoDaMensagem(m)}</p>}
    </>
  );
}

// a mensagem da pasta sem balão, como o comentário da tarefa da referência: avatar, nome em negrito,
// hora pequena e o texto abaixo; as ações aparecem no hover ou no foco (spec 074)
function Comentario(p: {
  m: MensagemChat;
  euId: string;
  nomeDe: (id: string) => string;
  aoResponder: () => void;
}) {
  const { m } = p;
  const nome = m.autorNome ?? "Colaborador";
  const anexos = m.anexos ?? [];
  return (
    <li className="group relative flex gap-3 rounded-md px-2 py-1.5 hover:bg-pairar focus-within:bg-pairar">
      <span
        aria-hidden="true"
        className="mt-0.5 grid size-8 shrink-0 place-items-center rounded-full bg-avatar text-xs font-semibold text-primary"
      >
        {iniciais(nome)}
      </span>
      <div className="min-w-0 flex-1 text-sm">
        <p className="flex items-baseline gap-2">
          <span className="truncate font-semibold">{nome}</span>
          <span className="shrink-0 text-[11px] text-muted-foreground tabular-nums">
            {horaDaMensagem(m.criadaEm)}
          </span>
        </p>
        {m.respostaA && (
          <p className="my-1 border-l-2 pl-2 text-xs text-muted-foreground">
            {m.respostaA.texto}
          </p>
        )}
        <Conteudo m={m} anexos={anexos} />
        {m.texto !== "" && <TextoComMencoes texto={m.texto} />}
        <Reacoes m={m} euId={p.euId} nomeDe={p.nomeDe} />
      </div>
      <div className="absolute -top-3 right-2 opacity-0 group-focus-within:opacity-100 group-hover:opacity-100">
        <Acoes m={m} euId={p.euId} aoResponder={p.aoResponder} compacta />
      </div>
    </li>
  );
}

export function Bolha(p: {
  m: MensagemChat;
  euId: string;
  nomeDe: (id: string) => string;
  aoResponder: () => void;
  plana?: boolean;
}) {
  if (p.plana) return <Comentario {...p} />;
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
        {!minha && (
          <p className="text-xs font-medium">{m.autorNome ?? "Colaborador"}</p>
        )}
        {m.respostaA && (
          <p className="mb-1 border-l-2 pl-2 text-xs opacity-80">
            {m.respostaA.texto}
          </p>
        )}
        {anexos.length > 0 && (
          <div className="my-1 space-y-1.5">
            {anexos.map((a) => (
              <Anexo key={a.id} a={a} audio={m.tipo === "audio"} />
            ))}
          </div>
        )}
        {m.texto !== "" && (
          <p className="break-words whitespace-pre-wrap">{m.texto}</p>
        )}
        {m.texto === "" && anexos.length === 0 && <p>{resumoDaMensagem(m)}</p>}
        {m.cacoAcaoId !== undefined && <DesfazerDaMensagem id={m.cacoAcaoId} />}
        <p className="mt-0.5 text-right text-[10px] tabular-nums opacity-70">
          {horaDaMensagem(m.criadaEm)}
        </p>
      </div>
      <Reacoes m={m} euId={p.euId} nomeDe={p.nomeDe} />
      <Acoes m={m} euId={p.euId} aoResponder={p.aoResponder} />
    </li>
  );
}
