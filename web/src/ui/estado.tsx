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

interface AvisoProps {
  consulta: { isRefetchError: boolean; isFetching: boolean; refetch: () => unknown };
}

// a tela já tem dado e a atualização falhou: nada sai do lugar, só avisa.
// Antes dele, a tela troca pelo EstadoErro só com isLoadingError (primeira carga)
export function AvisoDeFalha({ consulta }: AvisoProps) {
  if (!consulta.isRefetchError) return null;
  return (
    <div
      role="alert"
      className="flex shrink-0 flex-wrap items-center justify-between gap-x-3 gap-y-1 bg-atencao-fundo px-3 py-2 text-sm text-atencao"
    >
      Não foi possível atualizar. Nada do que está na tela se perdeu.
      <Button
        variante="contorno"
        tamanho="compacto"
        disabled={consulta.isFetching}
        onClick={() => void consulta.refetch()}
      >
        Tentar de novo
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
