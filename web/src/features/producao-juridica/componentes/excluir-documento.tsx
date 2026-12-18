import { useState } from "react";

import { Button } from "@/ui/button";

import { useApagarDocumento } from "../api/documentos";

export function ExcluirDocumento({ id, aoExcluir }: { id: string; aoExcluir: () => void }) {
  const apagar = useApagarDocumento();
  const [confirmando, setConfirmando] = useState(false);
  if (!confirmando) {
    return (
      <Button
        variante="fantasma"
        className="h-8 text-destructive"
        onClick={() => setConfirmando(true)}
      >
        Excluir
      </Button>
    );
  }
  return (
    <span className="flex flex-wrap items-center gap-2 text-sm">
      Excluir este documento?
      <Button
        className="h-8 bg-destructive hover:bg-destructive/90"
        disabled={apagar.isPending}
        onClick={() => apagar.mutate(id, { onSuccess: aoExcluir })}
      >
        Confirmar exclusão
      </Button>
      <Button variante="fantasma" className="h-8" onClick={() => setConfirmando(false)}>
        Manter
      </Button>
      {apagar.isError && (
        <span role="alert" className="text-destructive">
          Não foi possível excluir. Tente de novo.
        </span>
      )}
    </span>
  );
}
