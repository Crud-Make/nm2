import { useEffect, useRef } from "react";

import { Button } from "@/ui/button";

import type { Calculo } from "../../api/planilha";
import { ResultadoDoCalculo } from "./resultado-do-calculo";

type Props = { calculo: Calculo; aoRefazer: () => void; aoFechar: () => void };

/*
 * "Ver memória completa": o resultado inteiro (identificação, quadro-resumo, tabelas, critérios,
 * índices, observações e avisos por extenso) numa janela larga sobre a tela, com os mesmos
 * componentes de antes. Esc ou "Fechar" voltam para as três colunas.
 */
export function MemoriaCompleta({ calculo, aoRefazer, aoFechar }: Props) {
  const fechar = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    fechar.current?.focus();
    const tecla = (e: KeyboardEvent) => e.key === "Escape" && aoFechar();
    document.addEventListener("keydown", tecla);
    return () => document.removeEventListener("keydown", tecla);
  }, [aoFechar]);
  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center bg-black/40 p-2 sm:p-6"
      onMouseDown={(e) => e.target === e.currentTarget && aoFechar()}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label="Memória completa do cálculo"
        className="flex max-h-full w-full max-w-6xl flex-col overflow-hidden rounded-lg border bg-background shadow-lg"
      >
        <header className="flex shrink-0 items-center justify-between gap-3 border-b px-5 py-3">
          <h2 className="text-base font-semibold">Memória completa</h2>
          <Button ref={fechar} variante="contorno" className="h-8 px-3" onClick={aoFechar}>
            Fechar
          </Button>
        </header>
        {/* o resultado sem a própria moldura: a janela já é o cartão */}
        <div className="min-h-0 overflow-y-auto [&>article]:rounded-none [&>article]:border-0">
          <ResultadoDoCalculo
            calculo={calculo}
            aoRefazer={() => {
              aoFechar();
              aoRefazer();
            }}
          />
        </div>
      </div>
    </div>
  );
}
