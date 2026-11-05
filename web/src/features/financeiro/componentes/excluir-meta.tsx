import { useState } from "react";

import { Button } from "@/ui/button";

import { useApagarMeta } from "../api/metas";

// dois cliques: o primeiro pede a confirmação, o segundo apaga a meta com as tarefas
export function ExcluirMeta({ id, aoFechar }: { id: string; aoFechar: () => void }) {
  const [confirmando, setConfirmando] = useState(false);
  const apagar = useApagarMeta();
  const clicar = () =>
    confirmando ? apagar.mutate(id, { onSuccess: aoFechar }) : setConfirmando(true);
  return (
    <span className="flex items-center gap-2">
      <Button variante="fantasma" disabled={apagar.isPending} onClick={clicar}>
        {confirmando ? "Clique de novo para excluir" : "Excluir meta"}
      </Button>
      {apagar.isError && (
        <span role="alert" className="text-xs text-destructive">
          Não foi possível excluir.
        </span>
      )}
    </span>
  );
}
