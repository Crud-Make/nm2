import type { ReactNode } from "react";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useConexoes } from "../api/conexoes";
import { Cartao, COLUNAS } from "./cartao";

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
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h1 className="text-lg font-semibold">Conexões</h1>
        {consulta.data !== undefined && <Resumo conexoes={consulta.data} />}
      </div>
      {consulta.isPending ? (
        <Carregando rotulo="Lendo as conexões">
          <Esqueleto className="h-48 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler as conexões."
          aoTentar={() => void consulta.refetch()}
        />
      ) : (
        <div className="divide-y rounded-xl border bg-card">
          <CabecalhoDaTabela />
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

function CabecalhoDaTabela() {
  return (
    <div
      aria-hidden
      className={`${COLUNAS} hidden px-5 py-2 text-xs font-medium text-muted-foreground md:grid`}
    >
      <span>Conexão</span>
      <span>Conta</span>
      <span>Situação</span>
      <span>Última atividade</span>
      <span className="justify-self-end">Ação</span>
    </div>
  );
}

// o que importa de relance: quantas estão ligadas e o que caiu
function Resumo({ conexoes }: { conexoes: { situacao: string }[] }) {
  const ligadas = conexoes.filter((c) => c.situacao !== "nao_conectado").length;
  const problema = conexoes.filter(
    (c) => c.situacao === "caiu" || c.situacao === "vence_logo",
  ).length;
  return (
    <p className="text-sm text-muted-foreground tabular-nums">
      {ligadas} de {conexoes.length} conectadas
      {problema > 0 && <span className="text-atencao">, {problema} precisa de atenção</span>}
    </p>
  );
}
