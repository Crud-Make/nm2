import { useSuspenseQuery } from "@tanstack/react-query";

import { HistoricoDeLigacoes } from "@/features/ligacoes";
import { opcoesSessao } from "@/features/login";

// a pasta e o painel do funil recebem o histórico pronto (uma feature não importa outra)
export function LigacoesDoContato({ contatoId }: { contatoId: string }) {
  const { data: usuario } = useSuspenseQuery(opcoesSessao);
  if (usuario === null) return null;
  return (
    <HistoricoDeLigacoes
      contatoId={contatoId}
      usuario={{ nome: usuario.nome, admin: usuario.papel === "admin" }}
    />
  );
}
