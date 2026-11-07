import { useState } from "react";

import { Button } from "@/ui/button";

import { useApagarToken } from "../../api/importacoes";
import { ErroPerto, mensagemDoErro } from "../erro-perto";

// apagado, a importação não roda de novo sem um token novo
export function ApagarToken({ id }: { id: string }) {
  const [confirmando, setConfirmando] = useState(false);
  const apagar = useApagarToken(id);
  if (!confirmando) {
    return (
      <div className="flex flex-col gap-1">
        <Button variante="contorno" className="h-8 self-start" onClick={() => setConfirmando(true)}>
          Apagar token
        </Button>
        <ErroPerto texto={mensagemDoErro(apagar.error)} />
      </div>
    );
  }
  return (
    <div role="group" aria-label="Confirmar" className="flex flex-wrap items-center gap-2 text-sm">
      <span>Apagar o token guardado? Sem ele, a importação não roda de novo.</span>
      <Button
        className="h-8"
        disabled={apagar.isPending}
        onClick={() => apagar.mutate(undefined, { onSettled: () => setConfirmando(false) })}
      >
        Confirmar e apagar
      </Button>
      <Button variante="contorno" className="h-8" onClick={() => setConfirmando(false)}>
        Cancelar
      </Button>
    </div>
  );
}
