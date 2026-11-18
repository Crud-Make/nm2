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
    <li className="py-3">
      <div className="flex items-start gap-4">
        <Resumo resposta={resposta} />
        {pode && modo === "ver" && (
          <div className="flex shrink-0 gap-1">
            <Button variante="fantasma" onClick={() => setModo("editando")}>
              Editar
            </Button>
            <Button variante="fantasma" onClick={() => setModo("apagando")}>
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
    <div className="mt-3 max-w-xl space-y-2 border-l-2 border-atencao pl-3">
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
    <div className="min-w-0 flex-1">
      <p className="flex flex-wrap items-baseline gap-x-2 text-sm">
        <span className="font-medium">{resposta.titulo}</span>
        {resposta.atalho !== undefined && (
          <span className="text-muted-foreground">/{resposta.atalho}</span>
        )}
        <span className="text-xs text-muted-foreground">
          {resposta.compartilhada ? "Do escritório" : "Pessoal"}
        </span>
      </p>
      <p className="mt-0.5 line-clamp-2 text-sm whitespace-pre-line text-texto-2">
        {resposta.texto}
      </p>
    </div>
  );
}
