import { cn } from "cn";

import { SITUACOES, type Conexao } from "../formatacao";

const PONTO: Record<Conexao["situacao"], string> = {
  conectado: "bg-canal-acento",
  nao_conectado: "bg-muted-foreground/50",
  caiu: "bg-atencao",
  vence_logo: "bg-atencao",
};

const TEXTO: Record<Conexao["situacao"], string> = {
  conectado: "text-foreground",
  nao_conectado: "text-muted-foreground",
  caiu: "font-medium text-atencao",
  vence_logo: "font-medium text-atencao",
};

// ponto e texto juntos: a situação nunca depende só da cor
export function Selo({ situacao }: { situacao: Conexao["situacao"] }) {
  return (
    <span className={cn("inline-flex items-center gap-2 text-sm", TEXTO[situacao])}>
      <span aria-hidden className={cn("size-2 shrink-0 rounded-full", PONTO[situacao])} />
      {SITUACOES[situacao]}
    </span>
  );
}
