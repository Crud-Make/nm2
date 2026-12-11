import { useState } from "react";

import { Icone } from "./icones";

export interface EtapaDoMenu {
  id: string;
  rotulo: string;
}

// perdido: só "Reabrir", sem as etapas (spec 061); vivo: "Marcar como perdido"
interface Perda {
  aoPerder?: () => void;
  aoReabrir?: () => void;
}

export function Acoes(
  p: Perda & {
    nome: string;
    outras: EtapaDoMenu[];
    aoMover: (etapaId: string, rotulo: string) => void;
    aoVerConversa?: () => void;
    aoNaoLead: () => void;
  },
) {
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
          aoPerder={p.aoPerder === undefined ? undefined : fechar(p.aoPerder)}
          aoReabrir={p.aoReabrir === undefined ? undefined : fechar(p.aoReabrir)}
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

function Menu(
  p: Perda & {
    outras: EtapaDoMenu[];
    aoMover: (etapaId: string, rotulo: string) => void;
    aoVer?: () => void;
    aoNaoLead: () => void;
  },
) {
  return (
    <div
      role="menu"
      className="absolute top-6 right-0 z-10 w-52 rounded-lg border bg-card p-1 shadow-flutuante"
    >
      {p.aoVer !== undefined && <Item rotulo="Ver conversa" aoClicar={p.aoVer} />}
      {p.aoReabrir !== undefined && <Item rotulo="Reabrir" aoClicar={p.aoReabrir} />}
      {p.outras.map((etapa) => (
        <Item
          key={etapa.id}
          rotulo={etapa.rotulo}
          aoClicar={() => p.aoMover(etapa.id, etapa.rotulo)}
        />
      ))}
      {p.aoPerder !== undefined && <Item rotulo="Marcar como perdido" aoClicar={p.aoPerder} />}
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
