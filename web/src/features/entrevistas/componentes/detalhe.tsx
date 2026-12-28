import { cn } from "cn";

import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useCandidato } from "../api/candidatos";
import { STATUS, classeDoStatus, type CandidatoDetalhe } from "../rotulos";
import { DecisaoDoCandidato } from "./decisao";
import { SecaoDaEntrevista } from "./entrevista";
import { Linha } from "./linha";
import { Painel } from "./painel";
import { Sugestao } from "./sugestao";

export function Detalhe(p: { id: string; admin: boolean; aoFechar: () => void }) {
  const consulta = useCandidato(p.id);
  return (
    <Painel titulo={consulta.data?.nome ?? "Candidato"} aoFechar={p.aoFechar}>
      {consulta.isPending ? (
        <Carregando rotulo="Abrindo o candidato">
          <Esqueleto className="h-40 w-full" />
        </Carregando>
      ) : consulta.isLoadingError ? (
        <EstadoErro
          mensagem="Não foi possível abrir o candidato. Tente de novo."
          aoTentar={() => void consulta.refetch()}
        />
      ) : (
        <>
          <AvisoDeFalha consulta={consulta} />
          <Corpo candidato={consulta.data} admin={p.admin} />
        </>
      )}
    </Painel>
  );
}

function Corpo({ candidato, admin }: { candidato: CandidatoDetalhe; admin: boolean }) {
  return (
    <>
      <p className="text-sm text-muted-foreground">{candidato.vaga}</p>
      <span
        className={cn(
          "inline-flex rounded-lg border px-2 py-0.5 text-xs",
          classeDoStatus(candidato.status),
        )}
      >
        {STATUS[candidato.status]}
      </span>
      <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
        <Linha termo="Nome" valor={candidato.nome} />
        <Linha termo="E-mail" valor={candidato.email ?? "—"} />
        <Linha termo="Celular" valor={candidato.whatsapp} />
        <Linha termo="Vaga" valor={candidato.vaga} />
        {candidato.notas !== undefined && <Linha termo="Notas" valor={candidato.notas} />}
      </dl>
      <Sugestao candidato={candidato} />
      <SecaoDaEntrevista candidato={candidato} />
      <DecisaoDoCandidato candidato={candidato} admin={admin} />
    </>
  );
}
