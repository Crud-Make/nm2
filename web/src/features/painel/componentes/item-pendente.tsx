import { cn } from "cn";
import type { MouseEvent, ReactNode } from "react";

import type { ItemPendente } from "../api/pendencias-equipe";
import { diaEHora, diaEmSaoPaulo, textoDoVencimento } from "../formatacao";
import { Icone, type NomeDoIcone } from "./icones";
import { useSlots } from "./slots";

type Tipo = ItemPendente["tipo"];
type Papel = ItemPendente["papel"];

const DO_TIPO: Record<Tipo, { icone: NomeDoIcone; rotulo: string }> = {
  documento: { icone: "documento", rotulo: "Documento" },
  pendencia: { icone: "alerta", rotulo: "Pendência" },
  tarefa: { icone: "tarefa", rotulo: "Tarefa" },
};

const DO_PAPEL: Record<Papel, string> = {
  advogado: "como advogado(a)",
  estagiario: "como estagiário(a)",
  responsavel: "como responsável",
};

// clique comum vai pelo router (slot "abrir"); Ctrl/Cmd/meio abrem em nova aba pelo href
export function useAbrir(destino: string) {
  const { abrir } = useSlots();
  return (e: MouseEvent<HTMLAnchorElement>) => {
    if (abrir === undefined || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey) return;
    e.preventDefault();
    abrir(destino);
  };
}

function SeloDoPrazo({ prazo, hoje, agora }: { prazo: string; hoje: string; agora: Date }) {
  const vencido = Date.parse(prazo) < agora.getTime();
  return (
    <span
      className={cn(
        "rounded px-1.5 py-px text-[11px] font-semibold whitespace-nowrap first-letter:uppercase",
        vencido ? "bg-destructive/10 text-destructive" : "bg-atencao-fundo text-atencao",
      )}
    >
      {vencido ? "Vencido" : textoDoVencimento(diaEmSaoPaulo(prazo), hoje)}
    </span>
  );
}

function Corpo(p: { item: ItemPendente; hoje: string; agora: Date }) {
  const { item } = p;
  const tipo = DO_TIPO[item.tipo];
  return (
    <>
      <span className="mt-0.5 grid size-7 shrink-0 place-items-center rounded-md bg-muted text-texto-2">
        <Icone nome={tipo.icone} className="size-3.5" />
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex flex-wrap items-baseline gap-x-2">
          <span className="shrink-0 rounded border px-1.5 text-[10px] font-medium tracking-wide text-muted-foreground uppercase">
            {tipo.rotulo}
          </span>
          <span className="min-w-0 text-sm font-semibold break-words">{item.titulo}</span>
        </span>
        <span className="mt-0.5 flex flex-wrap items-center gap-x-1.5 gap-y-0.5 text-xs text-muted-foreground">
          {item.clienteNome !== undefined && <span>Pasta de {item.clienteNome}</span>}
          {item.clienteNome !== undefined && <span aria-hidden>·</span>}
          <span>{DO_PAPEL[item.papel]}</span>
          {item.prazo !== undefined && (
            <span className="flex items-center gap-1.5 whitespace-nowrap">
              <span aria-hidden>·</span>
              {item.fatal && <SeloDoPrazo prazo={item.prazo} hoje={p.hoje} agora={p.agora} />}
              <span className="tabular-nums">{diaEHora(item.prazo)}</span>
            </span>
          )}
        </span>
      </span>
    </>
  );
}

const LINHA = "flex items-start gap-3 rounded-lg px-2 py-2";

export function LinhaPendente(p: { item: ItemPendente; hoje: string; agora: Date }) {
  const aoClicar = useAbrir(p.item.destino);
  return (
    <li>
      <a
        href={p.item.destino}
        onClick={aoClicar}
        className={cn(
          LINHA,
          "group hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
        )}
      >
        <Corpo {...p} />
        <Icone
          nome="seta"
          className="mt-2 size-3.5 shrink-0 text-muted-foreground group-hover:text-foreground"
        />
      </a>
    </li>
  );
}

// a prévia do exemplo tem a mesma cara, mas não leva a lugar nenhum
export function LinhaDeExemplo(p: { item: ItemPendente; hoje: string; agora: Date }) {
  return (
    <li className={LINHA}>
      <Corpo {...p} />
    </li>
  );
}

export function LinkDaControladoria({ children }: { children: ReactNode }) {
  const aoClicar = useAbrir("/controladoria");
  return (
    <a
      href="/controladoria"
      onClick={aoClicar}
      className="rounded font-medium text-primary underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
    >
      {children}
    </a>
  );
}
