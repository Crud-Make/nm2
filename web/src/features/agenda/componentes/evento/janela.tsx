import type { ReactNode } from "react";

import { Button } from "@/ui/button";

interface Props {
  titulo: string;
  aoFechar: () => void;
  // lateral = painel encostado à direita; sem isso, centralizada
  lateral?: boolean;
  children: ReactNode;
}

export function Janela({ titulo, aoFechar, lateral, children }: Props) {
  return (
    <div
      className={`fixed inset-0 z-50 flex bg-black/40 ${lateral ? "justify-end" : "items-center justify-center p-4"}`}
      onKeyDown={(e) => e.key === "Escape" && aoFechar()}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label={titulo}
        className={`flex flex-col gap-4 overflow-y-auto bg-background p-5 shadow-lg ${lateral ? "h-full w-full max-w-md" : "max-h-full w-full max-w-lg rounded-2xl"}`}
      >
        <header className="flex items-center justify-between">
          <h2 className="text-[15px] font-semibold">{titulo}</h2>
          <Button type="button" variante="fantasma" onClick={aoFechar}>
            Fechar
          </Button>
        </header>
        {children}
      </div>
    </div>
  );
}
