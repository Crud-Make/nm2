import { cn } from "cn";

import { Button } from "@/ui/button";

import type { FiltroDoScanner } from "../../lib/conversores/imagem";
import { MiniaturasDoScanner } from "./miniaturas-do-scanner";
import type { Escaner } from "./use-escaner";

const FILTROS: { id: FiltroDoScanner; rotulo: string }[] = [
  { id: "documento", rotulo: "Documento" },
  { id: "colorido", rotulo: "Colorido" },
  { id: "pb", rotulo: "Preto e branco" },
];

// Passo 2 (NM ONE EscanerDocumento.tsx:312-422).
export function EtapaAjustar({
  escaner,
  aoAdicionar,
}: {
  escaner: Escaner;
  aoAdicionar: () => void;
}) {
  return (
    <>
      <div className="grid min-h-0 flex-1 overflow-y-auto lg:grid-cols-[minmax(0,1fr)_280px] lg:grid-rows-[minmax(0,1fr)] lg:overflow-hidden">
        <div className="flex min-h-0 flex-col bg-muted/40">
          <Previa escaner={escaner} />
          <BarraDaPagina escaner={escaner} />
        </div>
        <MiniaturasDoScanner escaner={escaner} aoAdicionar={aoAdicionar} />
      </div>
      <footer className="flex shrink-0 items-center gap-2 border-t px-5 py-3">
        <Button variante="fantasma" onClick={escaner.recomecar}>
          Recomeçar
        </Button>
        <Button
          className="ml-auto h-10 px-5"
          onClick={() => void escaner.gerarPdf()}
          disabled={escaner.carregando || !escaner.paginas.length}
        >
          {escaner.carregando ? "Gerando o PDF…" : "Gerar PDF"}
        </Button>
      </footer>
    </>
  );
}

function Previa({ escaner: { atual, indiceAtual, paginas } }: { escaner: Escaner }) {
  return (
    <div className="relative min-h-[46vh] flex-1 lg:min-h-0">
      <div className="absolute inset-4 flex items-center justify-center sm:inset-6">
        {atual && (
          <img
            src={atual.previa}
            alt={`Página ${indiceAtual + 1}`}
            className="max-h-full max-w-full rounded-md bg-white object-contain shadow-flutuante"
          />
        )}
      </div>
      <span className="absolute top-3 left-3 rounded-md border bg-card px-2.5 py-1 text-[11px] font-medium tabular-nums">
        Página {indiceAtual + 1} de {paginas.length}
      </span>
    </div>
  );
}

function BarraDaPagina({ escaner }: { escaner: Escaner }) {
  const acao = "h-8 px-3 text-xs";
  return (
    <div className="flex flex-wrap items-center justify-center gap-2 border-t bg-card px-4 py-3">
      <FiltroDaPagina escaner={escaner} />
      <Button variante="fantasma" className={acao} onClick={() => escaner.girar(-1)}>
        Girar para a esquerda
      </Button>
      <Button variante="fantasma" className={acao} onClick={() => escaner.girar(1)}>
        Girar para a direita
      </Button>
      <Button
        variante="fantasma"
        className={`${acao} hover:text-destructive`}
        onClick={escaner.excluir}
      >
        Tirar esta página
      </Button>
    </div>
  );
}

function FiltroDaPagina({ escaner }: { escaner: Escaner }) {
  const atual = escaner.atual?.filtro;
  return (
    <div
      role="group"
      aria-label="Filtro da página"
      className="inline-flex rounded-lg border bg-muted/40 p-0.5"
    >
      {FILTROS.map((f) => (
        <button
          key={f.id}
          type="button"
          aria-pressed={atual === f.id}
          onClick={() => escaner.alterar({ filtro: f.id })}
          className={cn(
            "h-8 rounded-lg px-3 text-xs font-medium",
            atual === f.id
              ? "bg-card text-foreground shadow-sm"
              : "text-muted-foreground hover:text-foreground",
          )}
        >
          {f.rotulo}
        </button>
      ))}
    </div>
  );
}
