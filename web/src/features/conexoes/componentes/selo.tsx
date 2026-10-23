import { cn } from "cn";

import { SITUACOES, type Conexao } from "../formatacao";

const CORES: Record<Conexao["situacao"], string> = {
  conectado: "bg-canal-acento-suave text-canal-acento-texto",
  nao_conectado: "bg-muted text-muted-foreground",
  caiu: "bg-atencao-fundo text-atencao",
  vence_logo: "bg-atencao-fundo text-atencao",
};

// cor e texto juntos: a situação nunca depende só da cor
export function Selo({ situacao }: { situacao: Conexao["situacao"] }) {
  return (
    <span className={cn("rounded-full px-2.5 py-0.5 text-xs font-semibold", CORES[situacao])}>
      {SITUACOES[situacao]}
    </span>
  );
}
