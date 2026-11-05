import { cn } from "cn";
import type { DragEvent } from "react";

import type { CartaoFunil, ColunaFunil } from "../api/funil";
import { tomDaColuna } from "../regras";
import { CartaoDoLead } from "./cartao-do-lead";

interface EtapaDoMenu {
  id: string;
  rotulo: string;
}

interface Props {
  coluna: ColunaFunil;
  indice: number;
  outras: EtapaDoMenu[];
  arrastandoId: string | null;
  alvo: boolean;
  aoArrastar: (contatoId: string) => void;
  aoSoltarArraste: () => void;
  aoSobre: (etapaId: string | null) => void;
  aoSoltar: () => void;
  aoMover: (cartao: CartaoFunil, etapaId: string, rotulo: string) => void;
  aoVerConversa: (conversaId: string) => void;
  aoAbrir: (cartao: CartaoFunil) => void;
  aoNaoLead: (cartao: CartaoFunil) => void;
}

export function ColunaDoFunil(p: Props) {
  const { etapa } = p.coluna;
  return (
    <section
      aria-label={etapa.rotulo}
      onDragOver={(evento) => sobre(evento, etapa.id, p.aoSobre)}
      onDragLeave={(evento) => {
        if (aindaDentro(evento.currentTarget, evento.relatedTarget)) return;
        p.aoSobre(null);
      }}
      onDrop={(evento) => {
        evento.preventDefault();
        p.aoSoltar();
      }}
      className={cn(
        "flex min-h-[200px] min-w-0 flex-col gap-2 rounded-xl border bg-muted/60 p-2",
        p.alvo && "ring-2 ring-canal-acento/50",
      )}
    >
      <Cabecalho
        rotulo={etapa.rotulo}
        descricao={etapa.descricao}
        total={p.coluna.total}
        indice={p.indice}
      />
      <Lista
        coluna={p.coluna}
        outras={p.outras}
        arrastandoId={p.arrastandoId}
        alvo={p.alvo}
        aoArrastar={p.aoArrastar}
        aoSoltarArraste={p.aoSoltarArraste}
        aoMover={p.aoMover}
        aoVerConversa={p.aoVerConversa}
        aoAbrir={p.aoAbrir}
        aoNaoLead={p.aoNaoLead}
      />
    </section>
  );
}

function sobre(evento: DragEvent<HTMLElement>, etapaId: string, aoSobre: (id: string) => void) {
  evento.preventDefault();
  aoSobre(etapaId);
}

function aindaDentro(atual: HTMLElement, destino: EventTarget | null): boolean {
  return destino instanceof Node && atual.contains(destino);
}

function verConversa(cartao: CartaoFunil, aoVer: (conversaId: string) => void) {
  const conversaId = cartao.conversaId;
  return conversaId === undefined ? undefined : () => aoVer(conversaId);
}

function Cabecalho(p: { rotulo: string; descricao: string; total: number; indice: number }) {
  return (
    <header className="min-w-0">
      <div className="mb-2 h-1 rounded-full" style={{ backgroundColor: tomDaColuna(p.indice) }} />
      <div className="flex min-w-0 items-center gap-1.5 px-0.5">
        <span className="min-w-0 truncate text-[11px] font-medium" title={p.descricao || undefined}>
          {p.rotulo}
        </span>
        <span className="ml-auto shrink-0 text-[11px] text-muted-foreground tabular-nums">
          {p.total}
        </span>
      </div>
    </header>
  );
}

function Lista(p: Omit<Props, "indice" | "alvo" | "aoSobre" | "aoSoltar"> & { alvo: boolean }) {
  if (p.coluna.cartoes.length === 0) {
    return (
      <p className="py-6 text-center text-[11px] text-muted-foreground/60">
        {p.alvo ? "Solte aqui" : "Vazio"}
      </p>
    );
  }
  return (
    <div className="flex min-w-0 flex-col gap-1.5">
      {p.coluna.cartoes.map((cartao) => (
        <CartaoDoLead
          key={cartao.contatoId}
          cartao={cartao}
          chave={p.coluna.etapa.chave}
          outras={p.outras}
          arrastando={p.arrastandoId === cartao.contatoId}
          aoArrastar={() => p.aoArrastar(cartao.contatoId)}
          aoSoltarArraste={p.aoSoltarArraste}
          aoMover={(etapaId, rotulo) => p.aoMover(cartao, etapaId, rotulo)}
          aoVerConversa={verConversa(cartao, p.aoVerConversa)}
          aoAbrir={() => p.aoAbrir(cartao)}
          aoNaoLead={() => p.aoNaoLead(cartao)}
        />
      ))}
    </div>
  );
}
