import { useState } from "react";

import { Button } from "@/ui/button";

import { useRemoverChave, type Provedor } from "../api/chaves";

// remover a chave da tela devolve o valor para a do arquivo do servidor (spec 025, cenário 7)
export function RemoverChave({ provedor }: { provedor: Provedor }) {
  const [confirmando, setConfirmando] = useState(false);
  const remover = useRemoverChave(provedor);
  if (!confirmando) {
    return (
      <Button variante="fantasma" className="h-8 px-2" onClick={() => setConfirmando(true)}>
        Remover chave da tela
      </Button>
    );
  }
  return (
    <div className="space-y-2 rounded-lg border p-3">
      <p className="text-sm">
        A chave salva pela tela some e volta a valer a do arquivo do servidor. Se o servidor não
        tiver chave, o provedor fica faltando.
      </p>
      <div className="flex gap-2">
        <Button
          className="h-8"
          disabled={remover.isPending}
          onClick={() => remover.mutate(undefined, { onSuccess: () => setConfirmando(false) })}
        >
          Remover chave
        </Button>
        <Button variante="contorno" className="h-8" onClick={() => setConfirmando(false)}>
          Cancelar
        </Button>
      </div>
      {remover.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível remover a chave. Tente de novo.
        </p>
      )}
    </div>
  );
}
