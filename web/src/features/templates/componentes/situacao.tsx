import { cn } from "cn";

import type { Template } from "@/api/tipos";

import { SITUACOES } from "../formatacao";

const PONTO: Record<Template["situacao"], string> = {
  aprovado: "bg-canal-acento",
  em_analise: "bg-atencao",
  recusado: "bg-destructive",
  pausado: "bg-atencao",
  desativado: "bg-muted-foreground/50",
};

// ponto e texto juntos: a situação nunca depende só da cor
export function Situacao({ situacao }: { situacao: Template["situacao"] }) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-2 text-sm",
        situacao === "desativado" && "text-muted-foreground",
        situacao === "recusado" && "font-medium text-destructive",
      )}
    >
      <span aria-hidden className={cn("size-2 shrink-0 rounded-full", PONTO[situacao])} />
      {SITUACOES[situacao]}
    </span>
  );
}
