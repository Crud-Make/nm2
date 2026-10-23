import type { ReactNode } from "react";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useConexoes } from "../api/conexoes";
import { Button } from "@/ui/button";

import { Cartao, COLUNAS } from "./cartao";

export type CartaoAberto = "outlook" | "google_agenda" | "leads";

interface Props {
  admin: boolean;
  aberto?: CartaoAberto;
  aoAbrir: (cartao: CartaoAberto | undefined) => void;
  // a rota monta as telas de outras features e a de Conexões só dá o lugar
  movimentacoes: ReactNode;
  agenda: ReactNode;
  // fontes de leads (feature captacao), montada pela rota
  leads: ReactNode;
}

export function TelaDeConexoes({ admin, aberto, aoAbrir, movimentacoes, agenda, leads }: Props) {
  const consulta = useConexoes();
  return (
    <main className="max-w-5xl space-y-6 p-4 md:px-10 md:py-8">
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
        <div className="divide-y border-y">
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
          <LinhaDeLeads
            aberto={aberto === "leads"}
            aoAlternar={(abrir) => aoAbrir(abrir ? "leads" : undefined)}
            conteudo={leads}
          />
        </div>
      )}
    </main>
  );
}

function CabecalhoDaTabela() {
  return (
    <div
      aria-hidden
      className={`${COLUNAS} hidden py-2 text-xs font-medium text-muted-foreground md:grid`}
    >
      <span>Conexão</span>
      <span>Conta</span>
      <span>Situação</span>
      <span>Última atividade</span>
      <span />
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

// não é uma conexão com terceiro: é a porta de entrada de leads, por isso fica em linha própria
function LinhaDeLeads(props: {
  aberto: boolean;
  aoAlternar: (abrir: boolean) => void;
  conteudo: ReactNode;
}) {
  return (
    <section aria-label="Receber leads" className="py-4">
      <div className={COLUNAS}>
        <h2 className="font-semibold">Receber leads</h2>
        <p className="text-sm text-muted-foreground md:col-span-3">
          Formulário do site e outros sistemas
        </p>
        <div className="mt-2 md:mt-0 md:justify-self-end">
          <Button
            variante="contorno"
            aria-expanded={props.aberto}
            onClick={() => props.aoAlternar(!props.aberto)}
          >
            {props.aberto ? "Fechar" : "Ver fontes"}
          </Button>
        </div>
      </div>
      {props.aberto && <div className="mt-4 border-t pt-4">{props.conteudo}</div>}
    </section>
  );
}
