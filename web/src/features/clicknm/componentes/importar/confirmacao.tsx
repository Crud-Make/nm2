import type { ReactNode } from "react";

import { Button } from "@/ui/button";

interface Props {
  children: ReactNode;
  confirmar: string;
  enviando: boolean;
  aoConfirmar: () => void;
  aoCancelar: () => void;
}

// o foco vai para o Cancelar: Enter repetido não confirma sem querer
export function Confirmacao(p: Props) {
  return (
    <div role="group" aria-label="Confirmar" className="flex flex-col gap-2 text-[13px]">
      <p>{p.children}</p>
      <div className="flex flex-wrap gap-2">
        <Button disabled={p.enviando} onClick={p.aoConfirmar}>
          {p.enviando ? "Enviando…" : p.confirmar}
        </Button>
        <Button variante="contorno" autoFocus disabled={p.enviando} onClick={p.aoCancelar}>
          Cancelar
        </Button>
      </div>
    </div>
  );
}
