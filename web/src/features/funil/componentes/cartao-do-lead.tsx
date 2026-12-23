import { cn } from "cn";

import type { CartaoFunil } from "../api/funil";
import { diasNaEtapa, iniciais, paradoHaDias, primeiroNome, rotuloDosDias } from "../regras";
import { Acoes, type EtapaDoMenu } from "./menu-do-cartao";

// cartão da coluna Perdido: o motivo no lugar da etapa, os dias contam desde a perda
interface Perda {
  motivo: string;
  desde: string;
}

interface Props {
  cartao: CartaoFunil;
  chave: string;
  outras: EtapaDoMenu[];
  aoMover: (etapaId: string, rotulo: string) => void;
  aoVerConversa?: () => void;
  aoAbrir: () => void;
  aoNaoLead: () => void;
  perda?: Perda;
  aoPerder?: () => void;
  aoReabrir?: () => void;
}

export function CartaoDoLead(p: Props) {
  const dias = diasNaEtapa(p.perda?.desde ?? p.cartao.etapaDesde);
  const nome = p.cartao.nome !== "" ? p.cartao.nome : p.cartao.telefone;
  return (
    <article aria-label={nome} className="group relative min-w-0 rounded-md border bg-card px-2 py-1.5">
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
          atencao={p.perda === undefined && paradoHaDias(dias, p.chave)}
          motivo={p.perda?.motivo}
          responsavel={p.cartao.responsavel?.nome}
        />
      </button>
      <Acoes {...p} nome={nome} />
    </article>
  );
}

function Iniciais({ nome }: { nome: string }) {
  return (
    <span className="grid h-6 w-6 shrink-0 place-items-center rounded-full bg-canal-acento-suave text-[10px] font-medium text-canal-acento">
      {iniciais(nome)}
    </span>
  );
}

interface PropsDoTexto {
  nome: string;
  dias: number;
  atencao: boolean;
  responsavel?: string;
  motivo?: string;
}

function Texto(p: PropsDoTexto) {
  return (
    <div className="min-w-0 flex-1">
      <p className="truncate text-xs leading-4 font-medium" title={p.nome}>
        {p.nome}
      </p>
      <p className="flex min-w-0 items-center gap-1 leading-4">
        <span
          className={cn(
            "shrink-0 text-[10px] tabular-nums",
            p.atencao ? "font-medium text-atencao" : "text-muted-foreground",
          )}
        >
          {rotuloDosDias(p.dias)}
        </span>
        {p.atencao && <span aria-hidden className="h-1 w-1 shrink-0 rounded-full bg-atencao" />}
        {p.motivo !== undefined && (
          <span className="truncate text-[10px] text-muted-foreground" title={p.motivo}>
            · {p.motivo}
          </span>
        )}
        {p.motivo === undefined && p.responsavel !== undefined && (
          <span className="truncate text-[10px] text-muted-foreground">
            · {primeiroNome(p.responsavel)}
          </span>
        )}
      </p>
    </div>
  );
}
