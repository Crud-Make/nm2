import { cn } from "cn";
import type { ReactNode } from "react";

import type { Lista } from "../api/tipos";
import { rotuloDaSprint } from "../sprints";
import type { PropsDeArraste } from "./use-arrasto";

interface CabecalhoProps {
  nome: string;
  cor: string;
  privado: boolean;
  // arquivado só aparece quando a pessoa pede "Mostrar arquivados" (055-A2)
  arquivado: boolean;
  aberto: boolean;
  podeConfigurar: boolean;
  aoAbrir: () => void;
  aoEditar: () => void;
  aoStatus: () => void;
  aoTags?: () => void;
  // "Ativar Sprints" no espaço, "Sprints" na pasta de sprints (055-J)
  aoSprints?: { rotulo: string; aoClicar: () => void };
  // o menu Mais do nó (055-A2); só quem configura recebe
  menu?: ReactNode;
}

export function Cabecalho(p: CabecalhoProps) {
  return (
    <div
      className={cn(
        "group relative flex h-7 items-center gap-2 rounded-md px-2 font-medium hover:bg-pairar",
        p.aberto && "bg-muted",
        p.arquivado && "opacity-60",
      )}
    >
      <span
        aria-hidden
        className="size-2.5 shrink-0 rounded-sm"
        style={{ backgroundColor: p.cor }}
      />
      <button
        type="button"
        onClick={p.aoAbrir}
        aria-current={p.aberto ? "page" : undefined}
        className="min-w-0 flex-1 truncate text-left"
      >
        {p.nome}
      </button>
      {p.arquivado && <MarcaDeArquivado />}
      {p.privado && <Cadeado />}
      {p.podeConfigurar && <AcoesDoCabecalho {...p} />}
    </div>
  );
}

function AcoesDoCabecalho(p: CabecalhoProps) {
  return (
    // ações sobre o fim da linha, só no hover ou no foco: o nome do nó fica inteiro (spec 098)
    <span className="absolute inset-y-0 right-1 flex items-center gap-1.5 rounded bg-card px-1.5 text-xs font-normal text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100 focus-within:opacity-100 [@media(hover:none)]:static [@media(hover:none)]:opacity-100">
      <AcaoDoNo rotulo="Editar" nome={p.nome} aoClicar={p.aoEditar} />
      <AcaoDoNo rotulo="Status" nome={p.nome} aoClicar={p.aoStatus} />
      {p.aoTags !== undefined && <AcaoDoNo rotulo="Tags" nome={p.nome} aoClicar={p.aoTags} />}
      {p.aoSprints !== undefined && (
        <button
          type="button"
          className="hover:text-foreground"
          onClick={p.aoSprints.aoClicar}
          aria-label={`${p.aoSprints.rotulo} em ${p.nome}`}
        >
          {p.aoSprints.rotulo}
        </button>
      )}
      {p.menu}
    </span>
  );
}

function AcaoDoNo(p: { rotulo: string; nome: string; aoClicar: () => void }) {
  const alvo = p.rotulo === "Editar" ? `Editar ${p.nome}` : `${p.rotulo} de ${p.nome}`;
  return (
    <button type="button" className="hover:text-foreground" onClick={p.aoClicar} aria-label={alvo}>
      {p.rotulo}
    </button>
  );
}

function Cadeado() {
  return (
    <svg
      role="img"
      aria-label="Privado"
      viewBox="0 0 24 24"
      className="size-3.5 text-muted-foreground"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
    >
      <rect x="5" y="11" width="14" height="10" rx="2" />
      <path d="M8 11V7a4 4 0 0 1 8 0v4" />
    </svg>
  );
}

export function Acionar({ rotulo, aoClicar }: { rotulo: string; aoClicar: () => void }) {
  return (
    <button
      type="button"
      onClick={aoClicar}
      className="h-7 rounded-md px-2 text-left text-xs text-muted-foreground hover:bg-pairar hover:text-foreground"
    >
      + {rotulo}
    </button>
  );
}

// a sprint na árvore: as datas, a marca "Atual"; a fechada fica apagada pela linha (055-J)
export function DatasDaSprint({ lista }: { lista: Lista }) {
  const datas = rotuloDaSprint(lista);
  if (datas === undefined) return null;
  return (
    <>
      <span className="shrink-0 text-xs text-muted-foreground tabular-nums">{datas}</span>
      {lista.sprint?.estado === "atual" && (
        <span className="shrink-0 rounded bg-muted px-1 text-[11px] font-medium text-foreground">
          Atual
        </span>
      )}
    </>
  );
}

function MarcaDeArquivado() {
  return <span className="shrink-0 text-[11px] font-normal text-muted-foreground">Arquivado</span>;
}

interface LinhaProps {
  lista: Lista;
  aberta: boolean;
  arraste: PropsDeArraste;
  aoAbrir: () => void;
  menu: ReactNode;
}

export function LinhaDaLista(p: LinhaProps) {
  const arquivada = Boolean(p.lista.arquivadoEm);
  return (
    <li {...p.arraste} className="group relative flex items-center gap-1">
      <button
        type="button"
        onClick={p.aoAbrir}
        aria-current={p.aberta ? "page" : undefined}
        className={cn(
          "flex h-7 min-w-0 flex-1 items-center gap-2 rounded-md px-2 text-left text-texto-2 hover:bg-pairar",
          p.aberta && "bg-muted font-medium text-foreground",
          (p.lista.sprint?.estado === "fechada" || arquivada) && "opacity-60",
        )}
      >
        <span
          aria-hidden
          className="size-2 shrink-0 rounded-full"
          style={{ backgroundColor: p.lista.cor }}
        />
        <span className="min-w-0 flex-1 truncate">{p.lista.nome}</span>
        {arquivada && <MarcaDeArquivado />}
        <DatasDaSprint lista={p.lista} />
        <span
          className="text-xs text-muted-foreground tabular-nums"
          aria-label={`${p.lista.abertas} abertas`}
        >
          {p.lista.abertas}
        </span>
      </button>
      {p.menu !== undefined && (
        <span className="absolute inset-y-0 right-1 flex items-center rounded bg-card px-1 text-xs text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100 focus-within:opacity-100 [@media(hover:none)]:static [@media(hover:none)]:opacity-100">
          {p.menu}
        </span>
      )}
    </li>
  );
}
