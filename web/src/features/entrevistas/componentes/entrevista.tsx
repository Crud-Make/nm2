import { useCandidato } from "../api/candidatos";
import type { CandidatoDetalhe, Entrevista } from "../rotulos";
import { Agendar } from "./agendar";
import { Avaliacao } from "./avaliacao";
import { Convite } from "./convite";
import { Transcricao } from "./transcricao";

export function SecaoDaEntrevista({ candidato }: { candidato: CandidatoDetalhe }) {
  const atual = candidato.entrevistas?.[0];
  if (candidato.status === "registrado") return <Agendar candidatoId={candidato.id} />;
  if (atual === undefined) return null;
  const aberta = candidato.status === "agendado" || candidato.status === "entrevistado";
  return (
    <section className="space-y-3 border-t pt-4">
      {emFila(atual) && <Acompanhar id={candidato.id} />}
      <h3 className="text-sm font-semibold">Entrevista</h3>
      <p className="text-sm">{atual.inicioPorExtenso ?? atual.inicio}</p>
      <a
        href={atual.linkReuniao}
        target="_blank"
        rel="noreferrer"
        className="block truncate text-sm underline"
      >
        {atual.linkReuniao}
      </a>
      {candidato.status === "agendado" && <Convite entrevista={atual} />}
      {aberta && <Transcricao id={atual.id} gravada={atual.temTranscricao} />}
      {atual.temTranscricao && <Avaliacao entrevista={atual} />}
    </section>
  );
}

function emFila(e: Entrevista): boolean {
  return e.convite?.situacao === "na_fila";
}

// segundo observador da mesma consulta, só para reconsultar enquanto há fila
function Acompanhar({ id }: { id: string }) {
  useCandidato(id, true);
  return null;
}
