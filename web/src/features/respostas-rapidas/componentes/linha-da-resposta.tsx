import { useState } from "react";

import { Button } from "@/ui/button";

import { useApagarResposta, type RespostaRapida } from "../api/respostas";
import { FormularioDeResposta } from "./formulario-de-resposta";

type Modo = "ver" | "editando" | "apagando";

// pessoal só aparece para o dono; a do escritório só o gestor/admin mexe (regra 9)
export function LinhaDaResposta({
  resposta,
  gestor,
}: {
  resposta: RespostaRapida;
  gestor: boolean;
}) {
  const [modo, setModo] = useState<Modo>("ver");
  const pode = !resposta.compartilhada || gestor;
  if (modo === "editando") {
    return (
      <li>
        <FormularioDeResposta resposta={resposta} gestor={gestor} aoFechar={() => setModo("ver")} />
      </li>
    );
  }
  return (
    <li className="py-1">
      <div className="flex min-h-[30px] items-center gap-3">
        <Resumo resposta={resposta} />
        {pode && modo === "ver" && (
          <div className="flex shrink-0 gap-1">
            <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={() => setModo("editando")}>
              Editar
            </Button>
            <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={() => setModo("apagando")}>
              Apagar
            </Button>
          </div>
        )}
      </div>
      {modo === "apagando" && (
        <ConfirmarApagar resposta={resposta} aoFechar={() => setModo("ver")} />
      )}
    </li>
  );
}

function ConfirmarApagar({
  resposta,
  aoFechar,
}: {
  resposta: RespostaRapida;
  aoFechar: () => void;
}) {
  const apagar = useApagarResposta(resposta.id);
  return (
    <div className="my-2 max-w-xl space-y-2 border-l-2 border-atencao pl-3">
      <p className="text-sm">Apagar "{resposta.titulo}"? Não dá para desfazer.</p>
      {apagar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível apagar. Tente de novo em instantes.
        </p>
      )}
      <div className="flex gap-2">
        <Button disabled={apagar.isPending} onClick={() => apagar.mutate()}>
          {apagar.isPending ? "Apagando…" : "Apagar resposta"}
        </Button>
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </div>
  );
}

function Resumo({ resposta }: { resposta: RespostaRapida }) {
  return (
    <div className="flex min-w-0 flex-1 items-baseline gap-x-2 text-sm">
      <p className="flex w-80 shrink-0 items-baseline gap-x-2">
        <span className="truncate font-medium" title={resposta.titulo}>
          {resposta.titulo}
        </span>
        {resposta.atalho !== undefined && (
          <span className="shrink-0 text-muted-foreground">/{resposta.atalho}</span>
        )}
        <span className="shrink-0 text-xs text-muted-foreground">
          {resposta.compartilhada ? "Do escritório" : "Pessoal"}
        </span>
      </p>
      <p className="min-w-0 flex-1 truncate text-texto-2" title={resposta.texto}>
        {resposta.texto}
      </p>
    </div>
  );
}
