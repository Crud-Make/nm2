import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { useApagarMinuta } from "../api/minutas";

function mensagem(erro: unknown): string {
  if (ehStatus(erro, 409))
    return "Esta minuta é o molde de um lote: as minutas dos outros clientes saíram dela. Ela não pode ser apagada.";
  if (ehStatus(erro, 404)) return "Esta minuta já foi apagada.";
  return "Não foi possível apagar. Tente de novo.";
}

// apagar não tem volta: a confirmação diz o que some
export function ApagarMinuta({ minutaId }: { minutaId: string }) {
  const apagar = useApagarMinuta();
  const [confirmando, setConfirmando] = useState(false);
  if (!confirmando) {
    return (
      <Button
        variante="fantasma"
        className="h-8"
        onClick={() => setConfirmando(true)}
      >
        Apagar de vez
      </Button>
    );
  }
  return (
    <div
      role="group"
      aria-label="Confirmar apagar"
      className="w-full space-y-2 py-1 text-sm"
    >
      <p>
        Some a minuta, todas as versões e os PDFs que só ela usa. Não dá para
        recuperar depois.
      </p>
      <div className="flex gap-1">
        <Button
          variante="contorno"
          className="h-8 text-destructive"
          disabled={apagar.isPending}
          onClick={() => apagar.mutate(minutaId)}
        >
          {apagar.isPending ? "Apagando…" : "Apagar minuta e versões"}
        </Button>
        <Button
          variante="fantasma"
          className="h-8"
          onClick={() => setConfirmando(false)}
        >
          Manter
        </Button>
      </div>
      {apagar.isError && (
        <p role="alert" className="text-destructive">
          {mensagem(apagar.error)}
        </p>
      )}
    </div>
  );
}
