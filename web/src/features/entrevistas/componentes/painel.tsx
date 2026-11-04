import type { ReactNode } from "react";

import { Button } from "@/ui/button";

export function Painel(p: { titulo: string; aoFechar: () => void; children: ReactNode }) {
  return (
    <div className="fixed inset-0 z-50 flex justify-end bg-black/40" onClick={p.aoFechar}>
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-candidato"
        tabIndex={-1}
        onClick={(evento) => evento.stopPropagation()}
        onKeyDown={(evento) => evento.key === "Escape" && p.aoFechar()}
        className="flex h-full w-full max-w-xl flex-col border-l bg-card shadow-flutuante"
      >
        <div className="flex items-center justify-between gap-3 border-b px-5 py-4">
          <h2 id="titulo-candidato" className="text-base font-semibold">
            {p.titulo}
          </h2>
          <Button variante="contorno" className="h-8" onClick={p.aoFechar}>
            Fechar
          </Button>
        </div>
        <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-5 py-4">{p.children}</div>
      </div>
    </div>
  );
}
