import { useState } from "react";

import { Button } from "@/ui/button";

import { FiltrosDasTarefas, type FiltrosDaTela } from "./filtros";
import { Icone } from "./icones";
import { ListaDeTarefas } from "./lista";
import { NovaTarefa } from "./nova-tarefa";

const INICIAL: FiltrosDaTela = { minhas: false, fatal: false, pagina: 1 };

function Cabecalho({ aoNova }: { aoNova: () => void }) {
  return (
    <header className="flex flex-wrap items-center justify-between gap-3">
      <h1 className="flex items-center gap-2 text-lg font-semibold">
        <Icone nome="lista" /> Tarefas
      </h1>
      <Button onClick={aoNova}>Nova tarefa</Button>
    </header>
  );
}

export function TelaDeTarefas(p: { aberto?: string; euId?: string }) {
  const [filtros, setFiltros] = useState(INICIAL);
  const [nova, setNova] = useState(false);
  const mudar = (parcial: Partial<FiltrosDaTela>) =>
    setFiltros((atual) => ({ ...atual, ...parcial, pagina: parcial.pagina ?? 1 }));
  return (
    <div className="space-y-4">
      <Cabecalho aoNova={() => setNova(true)} />
      {nova && <NovaTarefa euId={p.euId} aoFechar={() => setNova(false)} />}
      <FiltrosDasTarefas filtros={filtros} aoMudar={mudar} />
      <ListaDeTarefas
        filtros={filtros}
        aberto={p.aberto}
        aoPagina={(pagina) => mudar({ pagina })}
      />
    </div>
  );
}
