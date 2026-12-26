import { useEffect, useRef, useState } from "react";

import { Button } from "@/ui/button";

import type { PainelJuridico } from "../api/juridico";
import { Icone } from "./icones";
import { ListaDeTarefas, type FiltroDaLista } from "./juridico-tarefas";
import { Quadro } from "./quadro";
import { useSlots } from "./slots";

export function NovaTarefa() {
  const slots = useSlots();
  const [aberta, setAberta] = useState(false);
  if (slots.novaTarefa === undefined) return null;
  return (
    <>
      <Button variante="contorno" className="h-7 px-2.5 text-xs" onClick={() => setAberta(true)}>
        <Icone nome="mais" className="size-3.5" />
        Nova tarefa
      </Button>
      {aberta && slots.novaTarefa({ aoFechar: () => setAberta(false) })}
    </>
  );
}

// "Ver todas as tarefas": a lista com filtro, busca, área e as ações de concluir
export function TodasAsTarefas(p: { tarefas: PainelJuridico["tarefas"]; aoFechar: () => void }) {
  const [filtro, setFiltro] = useState<FiltroDaLista>("pendentes");
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => ref.current?.scrollIntoView?.({ behavior: "smooth", block: "start" }), []);
  return (
    <div ref={ref}>
      <Quadro
        titulo="Todas as tarefas"
        detalhe={`${p.tarefas.length} no total`}
        acao={
          <Button variante="contorno" className="h-8 px-3 text-xs" onClick={p.aoFechar}>
            Fechar lista
          </Button>
        }
      >
        <ListaDeTarefas tarefas={p.tarefas} filtro={filtro} aoFiltrar={setFiltro} />
      </Quadro>
    </div>
  );
}
