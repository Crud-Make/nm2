import { useEffect, type ReactNode } from "react";

import { Button } from "@/ui/button";

interface Props {
  titulo: string;
  subtitulo: string;
  aoFechar: () => void;
  extra?: ReactNode;
  children: ReactNode;
}

// Janela grande do scanner e do conversor (NM ONE formatos.tsx CLASSE_JANELA_GRANDE).
export function Janela({ titulo, subtitulo, aoFechar, extra, children }: Props) {
  useEffect(() => {
    const aoTeclar = (e: KeyboardEvent) => {
      if (e.key === "Escape") aoFechar();
    };
    window.addEventListener("keydown", aoTeclar);
    return () => window.removeEventListener("keydown", aoTeclar);
  }, [aoFechar]);

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 sm:p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-da-janela"
        className="flex h-full w-full flex-col overflow-hidden bg-card shadow-flutuante sm:h-[88vh] sm:max-w-5xl sm:rounded-lg sm:border"
      >
        <header className="flex shrink-0 items-center gap-3 border-b px-5 py-4">
          <div className="min-w-0 flex-1">
            <h2 id="titulo-da-janela" className="text-base leading-tight font-semibold">
              {titulo}
            </h2>
            <p className="mt-0.5 truncate text-xs text-muted-foreground">{subtitulo}</p>
          </div>
          {extra}
          <Button variante="fantasma" className="h-8 px-2" aria-label="Fechar" onClick={aoFechar}>
            ✕
          </Button>
        </header>
        {children}
      </div>
    </div>
  );
}

export function AvisoDeErro({ texto }: { texto?: string }) {
  if (!texto) return null;
  return (
    <p
      role="alert"
      className="rounded-lg border border-destructive/35 px-3 py-2 text-xs text-destructive"
    >
      {texto}
    </p>
  );
}
