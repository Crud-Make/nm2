import type { ReactNode } from "react";

// rótulo à esquerda, valor à direita: a ficha lê como um formulário denso
export function Linha({ rotulo, children }: { rotulo: string; children: ReactNode }) {
  return (
    <div className="grid grid-cols-[128px_1fr] items-start gap-2 text-[13px]">
      <span className="pt-1.5 text-muted-foreground">{rotulo}</span>
      <div className="min-w-0">{children}</div>
    </div>
  );
}
