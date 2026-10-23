import type { ReactNode } from "react";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useConexoes } from "../api/conexoes";
import { Cartao } from "./cartao";

export type CartaoAberto = "outlook" | "google_agenda";

interface Props {
  admin: boolean;
  aberto?: CartaoAberto;
  aoAbrir: (cartao: CartaoAberto | undefined) => void;
  // a rota monta as telas de outras features e a de Conexões só dá o lugar
  movimentacoes: ReactNode;
  agenda: ReactNode;
}

export function TelaDeConexoes({ admin, aberto, aoAbrir, movimentacoes, agenda }: Props) {
  const consulta = useConexoes();
  return (
    <main className="mx-auto max-w-5xl space-y-4 p-4 md:p-8">
      <h1 className="text-lg font-semibold">Conexões</h1>
      {consulta.isPending ? (
        <Carregando rotulo="Lendo as conexões">
          <Esqueleto className="h-24 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler as conexões."
          aoTentar={() => void consulta.refetch()}
        />
      ) : (
        <div className="divide-y rounded-xl border bg-card">
          {consulta.data.map((conexao) => (
            <Cartao
              key={conexao.tipo}
              conexao={conexao}
              admin={admin}
              aberto={aberto === conexao.tipo}
              aoAlternar={(abrir) => aoAbrir(abrir ? (conexao.tipo as CartaoAberto) : undefined)}
              conteudo={conexao.tipo === "outlook" ? movimentacoes : agenda}
            />
          ))}
        </div>
      )}
    </main>
  );
}
