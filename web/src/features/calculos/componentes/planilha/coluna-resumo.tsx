import "../calculos.css";
import "./resultado.css";

import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Esqueleto } from "@/ui/estado";

import { AcoesDaColuna } from "./acoes-do-calculo";
import type { PropsDaColunaResumo } from "./colunas";
import { MemoriaCompleta } from "./memoria-completa";
import { PaginaCarregando, PreviaDoPdf } from "./previa-do-pdf";
import { ResumoCompacto } from "./resumo-do-calculo";
import { BLOCO_DA_COLUNA, CABECALHO_DA_COLUNA, TITULO_DA_COLUNA } from "./visual";

/*
 * Coluna 3 da tela de Cálculos (design.md §6): o total e as parciais, a prévia real do PDF e os
 * arquivos. O cartão (borda, altura) é da casca; aqui vêm o cabeçalho, o miolo que rola por dentro
 * e o rodapé fixo com os botões, como nas outras duas colunas.
 */
export function ColunaResumo({ calculo, calculando, erro, aoRefazer }: PropsDaColunaResumo) {
  const [memoria, setMemoria] = useState(false);
  const pronto = calculo !== null && !calculando && erro === null;
  return (
    <section aria-labelledby="titulo-do-resumo" className="calculos flex h-full min-h-0 flex-col">
      <header className={CABECALHO_DA_COLUNA}>
        <h2 id="titulo-do-resumo" className={TITULO_DA_COLUNA}>
          Resumo e prévia do PDF
        </h2>
        {pronto && (
          <Button variante="fantasma" className="-mr-2 h-8 px-2.5 text-[13px]" onClick={aoRefazer}>
            Refazer
          </Button>
        )}
      </header>
      <Miolo calculo={calculo} calculando={calculando} erro={erro} />
      {pronto && (
        <footer className="shrink-0 border-t px-5 py-3">
          <AcoesDaColuna calculo={calculo} aoVerMemoria={() => setMemoria(true)} />
        </footer>
      )}
      {pronto && memoria && (
        <MemoriaCompleta
          calculo={calculo}
          aoRefazer={aoRefazer}
          aoFechar={() => setMemoria(false)}
        />
      )}
    </section>
  );
}

function Miolo({ calculo, calculando, erro }: Omit<PropsDaColunaResumo, "aoRefazer">) {
  if (calculando) return <Esqueletos />;
  if (erro !== null) {
    return (
      <Corpo>
        <p role="alert" className={`${BLOCO_DA_COLUNA} px-4 py-3 text-[13px] text-destructive`}>
          {erro}
        </p>
      </Corpo>
    );
  }
  if (calculo === null) {
    return (
      <Corpo>
        <p className={`${BLOCO_DA_COLUNA} px-4 py-3 text-[13px] text-texto-2`}>
          Ao calcular, aqui aparecem o total, as parciais e a prévia do PDF, com os botões para
          baixar em PDF, Word e Excel e anexar à pasta do cliente.
        </p>
      </Corpo>
    );
  }
  return (
    <Corpo>
      <ResumoCompacto resultado={calculo.resultado} />
      <PreviaDoPdf id={calculo.id} />
    </Corpo>
  );
}

function Corpo({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-5 pb-4">{children}</div>
  );
}

// esqueleto no formato real: o cartão do total com três parciais, a folha e os botões
function Esqueletos() {
  return (
    <>
      <div
        role="status"
        aria-label="Calculando"
        className="flex min-h-0 flex-1 flex-col gap-3 px-5 pb-4"
      >
        <div className={`${BLOCO_DA_COLUNA} space-y-3 px-4 py-3.5`}>
          <Esqueleto className="h-3 w-28" />
          <Esqueleto className="h-8 w-44" />
          <div className="grid grid-cols-3 gap-3 border-t pt-3">
            {[0, 1, 2].map((i) => (
              <Esqueleto key={i} className="h-8" />
            ))}
          </div>
        </div>
        <PaginaCarregando />
      </div>
      <div aria-hidden className="shrink-0 space-y-2 border-t px-5 py-3">
        <Esqueleto className="h-9 w-full" />
        <div className="grid grid-cols-2 gap-2">
          {[0, 1, 2, 3].map((i) => (
            <Esqueleto key={i} className="h-9" />
          ))}
        </div>
      </div>
    </>
  );
}
