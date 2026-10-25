import { useState } from "react";

import { Button } from "@/ui/button";

// o segredo vive só no estado deste componente; sair da tela apaga da memória
export function SegredoNovo({ valor }: { valor: string }) {
  const [copiado, setCopiado] = useState(false);
  const [falhou, setFalhou] = useState(false);
  async function copiar() {
    try {
      await navigator.clipboard.writeText(valor);
      setCopiado(true);
      setFalhou(false);
    } catch {
      setFalhou(true);
    }
  }
  return (
    <div className="space-y-1.5">
      <p role="status" className="text-sm text-atencao">
        Copie agora, não aparece de novo.
      </p>
      <div className="flex items-center gap-2">
        <input
          readOnly
          aria-label="Segredo"
          value={valor}
          onFocus={(e) => e.currentTarget.select()}
          className="h-9 min-w-0 flex-1 rounded-lg border border-input bg-card px-2 font-mono text-xs"
        />
        <Button variante="contorno" onClick={() => void copiar()}>
          {copiado ? "Copiado" : "Copiar segredo"}
        </Button>
      </div>
      {falhou && (
        <p role="alert" className="text-sm text-destructive">
          O navegador não deixou copiar. Selecione o texto e copie à mão.
        </p>
      )}
    </div>
  );
}
