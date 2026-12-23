import { cn } from "cn";
import type { ReactNode } from "react";

import { Button } from "./button";

export function EstadoVazio({ titulo, children }: { titulo: string; children?: ReactNode }) {
  return (
    <div className="flex h-full flex-col items-center justify-center gap-1 p-4 text-center">
      <p className="text-sm font-medium">{titulo}</p>
      {children !== undefined && (
        <p className="max-w-xs text-sm text-muted-foreground">{children}</p>
      )}
    </div>
  );
}

interface ErroProps {
  mensagem: string;
  aoTentar: () => void;
  rotuloDaAcao?: string;
}

export function EstadoErro({ mensagem, aoTentar, rotuloDaAcao = "Tentar de novo" }: ErroProps) {
  return (
    <div
      role="alert"
      className="flex h-full flex-col items-center justify-center gap-2 p-4 text-center"
    >
      <p className="max-w-xs text-sm text-destructive">{mensagem}</p>
      <Button variante="contorno" tamanho="compacto" onClick={aoTentar}>
        {rotuloDaAcao}
      </Button>
    </div>
  );
}

export function Esqueleto({ className }: { className?: string }) {
  return <div aria-hidden className={cn("animate-pulse rounded-md bg-muted", className)} />;
}

export function Carregando({ rotulo, children }: { rotulo: string; children: ReactNode }) {
  return (
    <div role="status" aria-label={rotulo} className="h-full">
      {children}
    </div>
  );
}
