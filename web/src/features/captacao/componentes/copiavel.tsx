import { useState } from "react";

import { Button } from "@/ui/button";

interface Props {
  rotulo: string;
  valor: string;
  // texto longo (formulário, curl) vai em área de texto; a URL, numa linha
  bloco?: boolean;
}

function useCopiar(valor: string) {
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
  return { copiado, falhou, copiar };
}

export function Copiavel({ rotulo, valor, bloco = false }: Props) {
  const { copiado, falhou, copiar } = useCopiar(valor);
  return (
    <div className="space-y-1.5">
      <div className="flex items-center justify-between gap-2">
        <span className="text-sm font-medium">{rotulo}</span>
        <Button
          variante="contorno"
          className="h-8"
          aria-label={`Copiar ${rotulo}`}
          onClick={() => void copiar()}
        >
          {copiado ? "Copiado" : "Copiar"}
        </Button>
      </div>
      <textarea
        readOnly
        aria-label={rotulo}
        rows={bloco ? 8 : 1}
        value={valor}
        onFocus={(e) => e.currentTarget.select()}
        className="w-full resize-none rounded-lg border border-input bg-card p-2 font-mono text-xs"
      />
      {falhou && (
        <p role="alert" className="text-sm text-destructive">
          O navegador não deixou copiar. Selecione o texto e copie à mão.
        </p>
      )}
    </div>
  );
}
