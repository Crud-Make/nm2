import type { ReactNode } from "react";

import { Button } from "@/ui/button";

import { baixarArquivo, tamanhoLegivel } from "../../lib/conversores/arquivo";
import type { Escaner, PdfPronto } from "./use-escaner";

interface Props {
  escaner: Escaner;
  pdf: PdfPronto;
  /** "Guardar na pasta" do cliente entra aqui (NM ONE GuardarNaPasta). */
  guardar?: ReactNode;
}

// Passo 3 (NM ONE EscanerDocumento.tsx:425-450).
export function EtapaGuardar({ escaner, pdf, guardar }: Props) {
  const { paginas } = escaner;
  return (
    <div className="min-h-0 flex-1 overflow-y-auto">
      <div className="grid gap-6 p-5 sm:p-7 md:grid-cols-[290px_minmax(0,1fr)]">
        <div className="flex flex-col gap-3">
          <div className="grid place-items-center rounded-lg bg-muted/40 p-6">
            <img
              src={paginas[0]?.previa}
              alt="Primeira página"
              className="w-44 rounded-md bg-white shadow-flutuante"
            />
          </div>
          <ResumoDoPdf paginas={paginas.length} bytes={pdf.blob.size} />
          <div className="flex gap-2">
            <Button
              variante="contorno"
              className="flex-1"
              onClick={() => baixarArquivo(pdf.blob, `${pdf.nome}.pdf`)}
            >
              Baixar
            </Button>
            <Button variante="fantasma" onClick={() => escaner.setEtapa("ajustar")}>
              Ajustar
            </Button>
          </div>
        </div>
        <div className="flex flex-col gap-3">
          {guardar}
          <Button variante="fantasma" className="self-start" onClick={escaner.recomecar}>
            Escanear outro
          </Button>
        </div>
      </div>
    </div>
  );
}

function ResumoDoPdf({ paginas, bytes }: { paginas: number; bytes: number }) {
  const total = `${paginas} ${paginas === 1 ? "página" : "páginas"}`;
  return (
    <div className="flex items-center gap-3 rounded-lg border p-3">
      <span className="rounded bg-destructive/10 px-1.5 py-0.5 text-[10px] font-bold text-destructive">
        PDF
      </span>
      <div className="min-w-0">
        <p className="text-sm font-medium">{total}</p>
        <p className="text-[11px] text-muted-foreground tabular-nums">{tamanhoLegivel(bytes)}</p>
      </div>
    </div>
  );
}
