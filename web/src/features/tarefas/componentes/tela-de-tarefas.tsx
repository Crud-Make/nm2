import { useState } from "react";

import { FiltrosDasTarefas, type FiltrosDaTela } from "./filtros";
import { Icone } from "./icones";
import { ListaDeTarefas } from "./lista";

const INICIAL: FiltrosDaTela = { minhas: false, fatal: false, pagina: 1 };

function Cabecalho() {
  return (
    <header className="flex flex-wrap items-center justify-between gap-3">
      <h1 className="flex items-center gap-2 text-lg font-semibold">
        <Icone nome="lista" /> Tarefas
      </h1>
    </header>
  );
}

export function TelaDeTarefas(p: { aberto?: string }) {
  const [filtros, setFiltros] = useState(INICIAL);
  const mudar = (parcial: Partial<FiltrosDaTela>) =>
    setFiltros((atual) => ({ ...atual, ...parcial, pagina: parcial.pagina ?? 1 }));
  return (
    <div className="space-y-4">
      <Cabecalho />
      <FiltrosDasTarefas filtros={filtros} aoMudar={mudar} />
      <ListaDeTarefas
        filtros={filtros}
        aberto={p.aberto}
        aoPagina={(pagina) => mudar({ pagina })}
      />
    </div>
  );
}
