import { useId, useState } from "react";

import type { components } from "@/api/esquema";
import { Esqueleto } from "@/ui/estado";

import { useResumo } from "../../api/resumo";
import { horarioNaLista } from "../../formatacao";

type Resumo = components["schemas"]["ResumoConversa"];

const FAIXA = "flex min-h-10 shrink-0 items-center gap-2 px-3 text-sm md:px-5";
const LINK =
  "shrink-0 font-medium text-canal-acento-texto underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

// faixa abaixo do cabeçalho: o resumo e os compromissos que a organização da ficha escreveu
export function ResumoDaConversa({ conversaId }: { conversaId: string }) {
  const consulta = useResumo(conversaId);
  return (
    <section
      aria-label="Resumo da conversa"
      className="shrink-0 border-b bg-card"
    >
      {consulta.isPending ? (
        <div role="status" aria-label="Lendo o resumo" className={FAIXA}>
          <Esqueleto className="h-3.5 w-72" />
        </div>
      ) : consulta.isError ? (
        <div role="alert" className={FAIXA}>
          <span className="text-muted-foreground">
            Não foi possível ler o resumo.
          </span>
          <button
            type="button"
            onClick={() => void consulta.refetch()}
            className={LINK}
          >
            Tentar de novo
          </button>
        </div>
      ) : consulta.data.resumo === "" &&
        consulta.data.compromissos.length === 0 ? (
        <p className={`${FAIXA} text-muted-foreground`}>
          O resumo aparece depois da primeira resposta automática.
        </p>
      ) : (
        <ResumoPronto resumo={consulta.data} />
      )}
    </section>
  );
}

function ResumoPronto({ resumo }: { resumo: Resumo }) {
  const [aberto, setAberto] = useState(false);
  const idDoCorpo = useId();
  const total = resumo.compromissos.length;
  return (
    <>
      <div className={FAIXA}>
        <p className="min-w-0 flex-1 truncate">
          <span className="font-medium">{aberto ? "Resumo" : "Resumo:"}</span>
          {!aberto && ` ${resumo.resumo}`}
        </p>
        {!aberto && total > 0 && (
          <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
            {total === 1 ? "1 compromisso" : `${total} compromissos`}
          </span>
        )}
        <button
          type="button"
          aria-expanded={aberto}
          aria-controls={idDoCorpo}
          onClick={() => setAberto((valor) => !valor)}
          className={LINK}
        >
          {aberto ? "Recolher" : "Ver resumo"}
        </button>
      </div>
      {aberto && <CorpoDoResumo id={idDoCorpo} resumo={resumo} />}
    </>
  );
}

function CorpoDoResumo({ id, resumo }: { id: string; resumo: Resumo }) {
  return (
    <div
      id={id}
      className="max-h-64 space-y-2 overflow-y-auto px-3 pb-3 text-sm md:px-5"
    >
      {resumo.resumo !== "" && (
        <p className="whitespace-pre-wrap">{resumo.resumo}</p>
      )}
      {resumo.compromissos.length > 0 && (
        <div>
          <p className="text-xs font-medium text-texto-2">Compromissos</p>
          <ul className="mt-1 list-disc space-y-0.5 pl-5">
            {resumo.compromissos.map((compromisso, i) => (
              <li key={i}>{compromisso}</li>
            ))}
          </ul>
        </div>
      )}
      {resumo.resumoEm !== undefined && (
        <p className="text-xs text-muted-foreground tabular-nums">
          Atualizado: {horarioNaLista(resumo.resumoEm)}
        </p>
      )}
    </div>
  );
}
