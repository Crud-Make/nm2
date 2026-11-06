import type { KeyboardEvent } from "react";

import { Label } from "@/ui/label";

interface Props {
  valor: string;
  aoMudar: (v: string) => void;
  // a caixa do pedido usa o teclado para fechar o menu do "/" e do "@"
  aoTeclar?: (evento: KeyboardEvent<HTMLTextAreaElement>) => void;
  dica?: string;
}

export function CampoDeInstrucao({ valor, aoMudar, aoTeclar, dica }: Props) {
  return (
    <div className="space-y-1">
      <Label htmlFor="instrucao-da-minuta">Instrução</Label>
      <textarea
        id="instrucao-da-minuta"
        maxLength={4000}
        rows={4}
        placeholder="O que a peça pede e o que destacar do caso"
        aria-describedby={dica === undefined ? undefined : "dica-da-instrucao"}
        className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none"
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
        onKeyDown={aoTeclar}
      />
      {dica !== undefined && (
        <p id="dica-da-instrucao" className="text-sm text-muted-foreground">
          {dica}
        </p>
      )}
    </div>
  );
}
