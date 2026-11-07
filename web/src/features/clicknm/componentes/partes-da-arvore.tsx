import { cn } from "cn";

import type { Lista } from "../api/tipos";
import { rotuloDaSprint } from "../sprints";

interface CabecalhoProps {
  nome: string;
  cor: string;
  privado: boolean;
  aberto: boolean;
  podeConfigurar: boolean;
  aoAbrir: () => void;
  aoEditar: () => void;
  aoStatus: () => void;
  aoTags?: () => void;
  // "Ativar Sprints" no espaço, "Sprints" na pasta de sprints (055-J)
  aoSprints?: { rotulo: string; aoClicar: () => void };
}

export function Cabecalho(p: CabecalhoProps) {
  return (
    <div
      className={cn(
        "group flex h-8 items-center gap-2 rounded-md px-2 font-medium hover:bg-pairar",
        p.aberto && "bg-muted",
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
      {p.privado && <Cadeado />}
      {p.podeConfigurar && <AcoesDoCabecalho {...p} />}
    </div>
  );
}

function AcoesDoCabecalho(p: CabecalhoProps) {
  return (
    <span className="flex gap-1 text-xs font-normal text-muted-foreground">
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
