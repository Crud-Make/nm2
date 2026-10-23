import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { ROTA_DE_CONECTAR, useAgenda } from "../api/agenda";
import { EscolhaDoCalendario } from "./escolha-do-calendario";

export type ResultadoDaConexao = "ok" | "erro";

const BOTAO_CONECTAR =
  "inline-flex h-9 pressionar items-center justify-center rounded-lg bg-primary px-4 text-sm font-medium text-primary-foreground hover:bg-primary/90 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

export function TelaDaAgenda({ conexao }: { conexao: ResultadoDaConexao | undefined }) {
  return (
    <main className="mx-auto max-w-xl space-y-4 p-4 md:p-8">
      <h1 className="text-lg font-semibold">Agenda</h1>
      {conexao === "ok" && (
        <p role="status" className="rounded-lg bg-canal-acento-suave p-3 text-sm">
          Google Agenda conectada.
        </p>
      )}
      {conexao === "erro" && (
        <p role="alert" className="rounded-lg bg-atencao-fundo p-3 text-sm text-atencao">
          Não foi possível conectar a Google Agenda. Tente de novo.
        </p>
      )}
      <section className="space-y-4 rounded-2xl bg-card p-5 shadow-flutuante">
        <Conteudo />
      </section>
    </main>
  );
}

function Conteudo() {
  const consulta = useAgenda();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo a agenda">
        <Esqueleto className="h-16 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler a agenda."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  return <PorStatus {...consulta.data} />;
}

type Dados = NonNullable<ReturnType<typeof useAgenda>["data"]>;

function PorStatus({ status, calendarioId, calendarioNome }: Dados) {
  if (status === "conectada") {
    return (
      <>
        <p className="text-sm">
          Conectada. A IA lê os horários livres e marca reuniões
          {calendarioNome !== undefined ? ` no calendário ${calendarioNome}` : ""}.
        </p>
        <EscolhaDoCalendario atual={calendarioId} />
      </>
    );
  }
  return (
    <>
      {status === "desconectada" ? (
        <p role="alert" className="rounded-lg bg-atencao-fundo p-3 text-sm text-atencao">
          A Google Agenda foi desconectada. Enquanto não conectar de novo, as conversas que pedem
          reunião passam para a equipe.
        </p>
      ) : (
        <p className="text-sm">
          Conecte a agenda do escritório para a IA oferecer horários e marcar reuniões com os
          clientes.
        </p>
      )}
      <a href={ROTA_DE_CONECTAR} className={BOTAO_CONECTAR}>
        Conectar Google Agenda
      </a>
    </>
  );
}
