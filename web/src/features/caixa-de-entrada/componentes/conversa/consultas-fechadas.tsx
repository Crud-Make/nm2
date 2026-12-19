import type { Consulta } from "../../api/consultas";
import { dataEHoraDoEscritorio } from "../../formatacao";
import {
  quemFez,
  ROTULO_DA_ACAO,
  rotuloDoStatus,
  ultimaResposta,
} from "../../regras/consulta";

// recolhido: o histórico é consulta de apoio, a conversa continua em primeiro plano (cenário 12)
export function ConsultasFechadas({ consultas }: { consultas: Consulta[] }) {
  if (consultas.length === 0) return null;
  return (
    <details className="group px-3 pb-2 text-sm md:px-5">
      <summary className="w-fit cursor-pointer rounded text-xs font-medium text-texto-2 underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none">
        Consultas anteriores ({consultas.length})
      </summary>
      <ul className="mt-2 divide-y border-t">
        {consultas.map((consulta) => (
          <ConsultaFechada key={consulta.id} consulta={consulta} />
        ))}
      </ul>
    </details>
  );
}

function ConsultaFechada({ consulta }: { consulta: Consulta }) {
  const resposta = ultimaResposta(consulta);
  return (
    <li className="space-y-0.5 py-2">
      <p className="flex flex-wrap items-baseline gap-x-2">
        <span className="font-medium">{consulta.titulo}</span>
        <span className="text-xs text-muted-foreground">
          {rotuloDoStatus(consulta.status)}
        </span>
        {consulta.fechadaEm !== undefined && (
          <span className="ml-auto text-xs text-muted-foreground tabular-nums">
            {dataEHoraDoEscritorio(consulta.fechadaEm)}
          </span>
        )}
      </p>
      {resposta !== undefined && (
        <p className="text-texto-2">
          <span className="font-medium">
            {quemFez(resposta)}
            {resposta.acao !== undefined &&
              ` · ${ROTULO_DA_ACAO[resposta.acao]}`}
          </span>
          {resposta.texto !== undefined && ` — ${resposta.texto}`}
        </p>
      )}
    </li>
  );
}
