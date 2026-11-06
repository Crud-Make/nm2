import { useState } from "react";

import type { ResultadoDaBusca } from "../api/busca";
import { PainelDaIA } from "./painel-da-ia";
import { ResultadosDoTexto } from "./resultados-do-texto";
import { useBarra } from "./use-barra";

const CAMPO =
  "h-9 w-full rounded-lg border bg-background px-3 text-sm outline-none placeholder:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring";
const LISTA =
  "absolute top-full left-0 z-50 mt-2 max-h-[70vh] w-[min(38rem,calc(100vw-2rem))] overflow-y-auto rounded-lg border bg-popover p-2 text-popover-foreground shadow-lg";

// a barra do topo (GlobalSearchBar.tsx do NM ONE): texto enquanto digita, IA só quando a pessoa pede
export function BarraDeBusca({ aoAbrir }: { aoAbrir: (r: ResultadoDaBusca) => void }) {
  const { caixa, entrada, query, digitar, termo, aberto, setAberto } = useBarra();
  const [comIA, setComIA] = useState(false);
  const abrir = (r: ResultadoDaBusca) => {
    setAberto(false);
    aoAbrir(r);
  };
  return (
    <div ref={caixa} className="relative w-full max-w-sm min-w-0">
      <input
        ref={entrada}
        value={query}
        onChange={(e) => {
          digitar(e.target.value);
          setComIA(false);
        }}
        onFocus={() => setAberto(true)}
        maxLength={600}
        placeholder="Pesquisar (Ctrl K)"
        aria-label="Pesquisar na plataforma"
        className={CAMPO}
      />
      {aberto && (comIA || termo.length >= 2) && (
        <div className={LISTA}>
          {comIA ? (
            <PainelDaIA perguntaInicial={termo} aoAbrir={abrir} />
          ) : (
            <ResultadosDoTexto termo={termo} aoAbrir={abrir} aoInvestigar={() => setComIA(true)} />
          )}
        </div>
      )}
    </div>
  );
}
