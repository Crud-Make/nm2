import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { detalheDoErro } from "../api/problema";
import { usePedirRevisao, useRevisoes } from "../api/revisoes";
import { EscolherArquivo } from "./escolher-arquivo";
import { LinhaDaRevisao } from "./linha-da-revisao";

const LIMITE_REVISAO = 20 * 1024 * 1024;

function mensagemDoEnvio(erro: unknown): string {
  if (ehStatus(erro, 422))
    return detalheDoErro(erro) ?? "Envie a peça em .docx ou PDF.";
  if (ehStatus(erro, 413)) return "A peça passa de 20 MB.";
  if (ehStatus(erro, 429))
    return "Muitas peças seguidas. Espere um minuto e envie de novo.";
  return "Não foi possível enviar a peça. Tente de novo.";
}

// a peça vem de fora (inclusive da parte contrária): a IA aponta citação, argumento e forma
export function RevisarPeca() {
  const enviar = usePedirRevisao();
  const [grande, setGrande] = useState(false);
  return (
    <section aria-labelledby="titulo-revisar" className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="titulo-revisar" className="text-base font-semibold">
          Revisar peça
        </h2>
        <EscolherArquivo
          rotulo="Enviar peça (.docx ou PDF)"
          aceita=".docx,.pdf,application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document"
          ocupado={enviar.isPending}
          aoEscolher={(arquivo) => {
            setGrande(arquivo.size > LIMITE_REVISAO);
            if (arquivo.size <= LIMITE_REVISAO)
              enviar.mutate({ arquivo, chave: crypto.randomUUID() });
          }}
        />
      </div>
      <p className="text-sm text-muted-foreground">
        Nomes e dados pessoais da peça ficam escondidos da IA. Só você vê as
        suas revisões.
      </p>
      {grande && (
        <p className="text-sm text-destructive">A peça passa de 20 MB.</p>
      )}
      {enviar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoEnvio(enviar.error)}
        </p>
      )}
      <ListaDeRevisoes />
    </section>
  );
}

function ListaDeRevisoes() {
  const consulta = useRevisoes();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo as revisões">
        <Esqueleto className="h-12 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler as revisões."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) {
    return (
      <EstadoVazio titulo="Nenhuma peça revisada">
        Envie uma peça para ver os apontamentos de citação, argumento e forma.
      </EstadoVazio>
    );
  }
  return (
    <ul className="divide-y border-y">
      {consulta.data.map((r) => (
        <LinhaDaRevisao key={r.id} revisao={r} />
      ))}
    </ul>
  );
}
