import { cn } from "cn";
import { useState } from "react";

import type { CartaoFunil } from "../api/funil";
import { diasNaEtapa, iniciais, paradoHaDias, primeiroNome, rotuloDosDias } from "../regras";
import { Icone } from "./icones";

interface EtapaDoMenu {
  id: string;
  rotulo: string;
}

interface Props {
  cartao: CartaoFunil;
  chave: string;
  outras: EtapaDoMenu[];
  arrastando: boolean;
  aoArrastar: () => void;
  aoSoltarArraste: () => void;
  aoMover: (etapaId: string, rotulo: string) => void;
  aoVerConversa?: () => void;
  aoAbrir: () => void;
  aoNaoLead: () => void;
}

export function CartaoDoLead(p: Props) {
  const dias = diasNaEtapa(p.cartao.etapaDesde);
  const nome = p.cartao.nome !== "" ? p.cartao.nome : p.cartao.telefone;
  return (
    <article
      draggable
      aria-label={nome}
      onDragStart={(evento) => {
        evento.dataTransfer?.setData("text/plain", p.cartao.contatoId);
        p.aoArrastar();
      }}
      onDragEnd={p.aoSoltarArraste}
      className={cn(
        "group relative min-w-0 cursor-grab rounded-lg border bg-card p-2",
        p.arrastando && "opacity-40",
      )}
    >
      <button
        type="button"
        aria-label={`Abrir painel de ${nome}`}
        onClick={p.aoAbrir}
        className="flex w-full min-w-0 items-start gap-2 text-left"
      >
        <Iniciais nome={p.cartao.nome} />
        <Texto
          nome={nome}
          dias={dias}
          atencao={paradoHaDias(dias, p.chave)}
          responsavel={p.cartao.responsavel?.nome}
        />
      </button>
      <Acoes {...p} nome={nome} />
    </article>
  );
}

function Iniciais({ nome }: { nome: string }) {
  return (
    <span className="grid h-7 w-7 shrink-0 place-items-center rounded-full bg-canal-acento-suave text-[10px] font-medium text-canal-acento">
      {iniciais(nome)}
    </span>
  );
}

function Texto(p: { nome: string; dias: number; atencao: boolean; responsavel?: string }) {
  return (
    <div className="min-w-0 flex-1">
      <p className="truncate text-xs font-medium" title={p.nome}>
        {p.nome}
      </p>
      <p className="mt-0.5 flex min-w-0 items-center gap-1">
        <span
          className={cn(
            "shrink-0 text-[10px] tabular-nums",
            p.atencao ? "font-medium text-atencao" : "text-muted-foreground",
          )}
        >
          {rotuloDosDias(p.dias)}
        </span>
        {p.atencao && <span aria-hidden className="h-1 w-1 shrink-0 rounded-full bg-atencao" />}
        {p.responsavel !== undefined && (
          <span className="truncate text-[10px] text-muted-foreground">
            · {primeiroNome(p.responsavel)}
          </span>
        )}
      </p>
    </div>
  );
}

function Acoes(p: {
  nome: string;
  outras: EtapaDoMenu[];
  aoMover: (etapaId: string, rotulo: string) => void;
  aoVerConversa?: () => void;
  aoNaoLead: () => void;
}) {
  const [aberto, setAberto] = useState(false);
  const fechar = (acao: () => void) => () => {
    setAberto(false);
    acao();
  };
  return (
    <div
      className="absolute top-1.5 right-1.5 flex items-center rounded-md bg-card opacity-0 group-hover:opacity-100 focus-within:opacity-100 max-sm:opacity-100"
      onBlur={(evento) => fecharSeSaiu(evento, () => setAberto(false))}
    >
      {p.aoVerConversa !== undefined && <BotaoVer nome={p.nome} aoVer={p.aoVerConversa} />}
      <BotaoDoMenu nome={p.nome} aberto={aberto} aoAlternar={() => setAberto((v) => !v)} />
      {aberto && (
        <Menu
          outras={p.outras}
          aoVer={p.aoVerConversa === undefined ? undefined : fechar(p.aoVerConversa)}
          aoMover={(id, rotulo) => fechar(() => p.aoMover(id, rotulo))()}
          aoNaoLead={fechar(p.aoNaoLead)}
        />
      )}
    </div>
  );
}

function fecharSeSaiu(
  evento: { relatedTarget: EventTarget | null; currentTarget: HTMLElement },
  fechar: () => void,
) {
  const destino = evento.relatedTarget;
  if (destino instanceof Node && evento.currentTarget.contains(destino)) return;
  fechar();
}

function BotaoVer({ nome, aoVer }: { nome: string; aoVer: () => void }) {
  return (
    <button
      type="button"
      aria-label={`Ver conversa de ${nome}`}
      title="Ver conversa"
      onClick={aoVer}
      className="grid h-5 w-5 place-items-center text-muted-foreground hover:text-canal-acento"
    >
      <Icone nome="conversa" className="h-3 w-3" />
    </button>
  );
}

function BotaoDoMenu(p: { nome: string; aberto: boolean; aoAlternar: () => void }) {
  return (
    <button
      type="button"
      aria-label={`Ações de ${p.nome}`}
      aria-expanded={p.aberto}
      aria-haspopup="menu"
      onClick={p.aoAlternar}
      className="grid h-5 w-5 place-items-center text-muted-foreground hover:text-foreground"
    >
      <Icone nome="mais" className="h-3 w-3" />
    </button>
  );
}

function Menu(p: {
  outras: EtapaDoMenu[];
  aoMover: (etapaId: string, rotulo: string) => void;
  aoVer?: () => void;
  aoNaoLead: () => void;
}) {
  return (
    <div
      role="menu"
      className="absolute top-6 right-0 z-10 w-52 rounded-lg border bg-card p-1 shadow-flutuante"
    >
      {p.aoVer !== undefined && <Item rotulo="Ver conversa" aoClicar={p.aoVer} />}
      {p.outras.map((etapa) => (
        <Item
          key={etapa.id}
          rotulo={etapa.rotulo}
          aoClicar={() => p.aoMover(etapa.id, etapa.rotulo)}
        />
      ))}
      {/* não apaga nada: a conversa fica na caixa (spec 036, item 17) */}
      <Item rotulo="Não é lead" aoClicar={p.aoNaoLead} />
    </div>
  );
}

function Item({ rotulo, aoClicar }: { rotulo: string; aoClicar: () => void }) {
  return (
    <button
      type="button"
      role="menuitem"
      onClick={aoClicar}
      className="w-full rounded px-2 py-1.5 text-left text-sm hover:bg-pairar"
    >
      {rotulo}
    </button>
  );
}
