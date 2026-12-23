import { useEffect, useRef } from "react";

import type { CalculoResumo } from "../../api/planilha";
import { CalculosRecentes } from "./calculos-recentes";
import { Icone } from "./icones";

type Props = { aoFechar: () => void; aoAbrir: (c: CalculoResumo) => void };

/*
 * Histórico de cálculos (design.md §6): os recentes num painel à direita, por cima da tela.
 * Esc ou o fundo fecham; abrir um cálculo fecha o painel e mostra o resumo na coluna 3.
 */
// ao abrir, o foco vai ao "Fechar"; Esc fecha
function useFecharComEsc(aoFechar: () => void) {
  const fechar = useRef<HTMLButtonElement>(null);
  const atual = useRef(aoFechar);
  useEffect(() => {
    atual.current = aoFechar;
  });
  useEffect(() => {
    fechar.current?.focus();
    const tecla = (e: KeyboardEvent) => {
      if (e.key === "Escape") atual.current();
    };
    window.addEventListener("keydown", tecla);
    return () => window.removeEventListener("keydown", tecla);
  }, []);
  return fechar;
}

export function HistoricoLateral({ aoFechar, aoAbrir }: Props) {
  const fechar = useFecharComEsc(aoFechar);
  return (
    <div className="fixed inset-0 z-50 flex justify-end">
      <button
        type="button"
        aria-hidden
        tabIndex={-1}
        onClick={aoFechar}
        className="absolute inset-0 bg-black/40"
      />
      <aside
        role="dialog"
        aria-modal="true"
        aria-labelledby="calculos-recentes"
        className="calculos relative flex h-full w-full max-w-md flex-col border-l bg-background shadow-xl"
      >
        <div className="absolute top-3 right-3">
          <button
            ref={fechar}
            type="button"
            onClick={aoFechar}
            aria-label="Fechar o histórico"
            className="rounded-sm p-1 text-muted-foreground hover:bg-pairar hover:text-foreground focus-visible:outline-2 focus-visible:outline-(--calc-acento)"
          >
            <Icone nome="fechar" />
          </button>
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto px-4 py-4">
          <CalculosRecentes
            aoAbrir={(c) => {
              aoAbrir(c);
              aoFechar();
            }}
          />
        </div>
      </aside>
    </div>
  );
}
