import { cn } from "cn";

import { useRotuloDaArea } from "../api/clientes";
import type { Pasta } from "../api/pasta";
import { estiloDaPasta } from "../estilos";
import { CampoQueGrava } from "./campo-que-grava";
import { Icone } from "./icones";

// o topo da pasta como a tarefa da referência: a área com o ícone na cor do cliente e o título
// grande, que é o nome editável (spec 070, cenários 1 e 7)
export function CabecalhoDaDemanda({ pasta }: { pasta: Pasta }) {
  const estilo = estiloDaPasta(pasta);
  const rotuloDaArea = useRotuloDaArea();
  return (
    <header className="space-y-1">
      <p className="flex items-center gap-1.5 px-1 text-xs text-muted-foreground">
        <span
          aria-hidden="true"
          className={cn(
            "grid size-5 place-items-center rounded text-white",
            estilo.fundo,
          )}
        >
          <Icone nome={estilo.icone} classe="size-3" />
        </span>
        {rotuloDaArea(pasta.area)}
      </p>
      <CampoQueGrava
        pasta={pasta}
        campo="nome"
        rotulo="Nome do cliente"
        titulo
      />
    </header>
  );
}
