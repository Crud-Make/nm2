import { cn } from "cn";

import type { Pagina } from "./paginas";
import type { Escaner } from "./use-escaner";

// Lista de páginas com troca de ordem (NM ONE EscanerDocumento.tsx:357-410).
export function MiniaturasDoScanner({
  escaner,
  aoAdicionar,
}: {
  escaner: Escaner;
  aoAdicionar: () => void;
}) {
  const { paginas } = escaner;
  return (
    <aside className="flex min-h-0 flex-col border-t lg:border-t-0 lg:border-l">
      <div className="flex items-baseline justify-between gap-2 px-4 pt-4 pb-2">
        <p className="text-xs font-semibold">Páginas</p>
        {paginas.length > 1 && (
          <p className="text-[11px] text-muted-foreground">setas mudam a ordem</p>
        )}
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-4 pb-4">
        <div className="grid grid-cols-3 gap-2.5 sm:grid-cols-4 lg:grid-cols-2">
          {paginas.map((p, i) => (
            <Miniatura key={p.id} escaner={escaner} pagina={p} indice={i} />
          ))}
          <BotaoAdicionar
            rotulo="Adicionar página"
            desligado={escaner.carregando}
            aoClicar={aoAdicionar}
          />
        </div>
      </div>
    </aside>
  );
}

function Miniatura({
  escaner,
  pagina,
  indice,
}: {
  escaner: Escaner;
  pagina: Pagina;
  indice: number;
}) {
  const total = escaner.paginas.length;
  return (
    <div className="relative">
      <button
        type="button"
        onClick={() => escaner.setSelecionada(pagina.id)}
        aria-label={`Ver página ${indice + 1}`}
        className={cn(
          "relative block aspect-[3/4] w-full overflow-hidden rounded-lg bg-white",
          pagina.id === escaner.atual?.id
            ? "ring-2 ring-primary"
            : "ring-1 ring-border hover:ring-primary/50",
        )}
      >
        <img src={pagina.previa} alt="" className="h-full w-full object-cover" />
        <Numero valor={indice + 1} />
      </button>
      {total > 1 && <SetasDaPagina escaner={escaner} id={pagina.id} indice={indice} />}
    </div>
  );
}

function SetasDaPagina({ escaner, id, indice }: { escaner: Escaner; id: string; indice: number }) {
  const ultima = indice === escaner.paginas.length - 1;
  return (
    <div className="absolute top-1 right-1 flex gap-0.5">
      <Seta
        rotulo="Mover para antes"
        desligada={indice === 0}
        aoClicar={() => escaner.mover(id, -1)}
      >
        ‹
      </Seta>
      <Seta rotulo="Mover para depois" desligada={ultima} aoClicar={() => escaner.mover(id, 1)}>
        ›
      </Seta>
    </div>
  );
}

export function Numero({ valor }: { valor: number }) {
  return (
    <span className="absolute bottom-1 left-1 grid h-5 min-w-5 place-items-center rounded-full bg-foreground/80 px-1 text-[10px] font-bold text-background tabular-nums">
      {valor}
    </span>
  );
}

interface PropsDoAdicionar {
  rotulo: string;
  desligado?: boolean;
  aoClicar: () => void;
}

export function BotaoAdicionar({ rotulo, desligado, aoClicar }: PropsDoAdicionar) {
  return (
    <button
      type="button"
      onClick={aoClicar}
      disabled={desligado}
      className="flex aspect-[3/4] flex-col items-center justify-center gap-1.5 rounded-lg border-2 border-dashed text-muted-foreground hover:border-primary/50 hover:text-primary"
    >
      <span className="text-lg">+</span>
      <span className="text-[11px] font-medium">{rotulo}</span>
    </button>
  );
}

interface PropsDaSeta {
  rotulo: string;
  desligada: boolean;
  aoClicar: () => void;
  children: string;
}

export function Seta({ rotulo, desligada, aoClicar, children }: PropsDaSeta) {
  return (
    <button
      type="button"
      aria-label={rotulo}
      disabled={desligada}
      onClick={aoClicar}
      className="grid h-6 w-6 place-items-center rounded-full border bg-card text-sm disabled:opacity-35"
    >
      {children}
    </button>
  );
}
