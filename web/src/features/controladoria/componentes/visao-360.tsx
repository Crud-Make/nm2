import type { ReactNode } from "react";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useTarefasDaPasta, type Tarefa } from "../api/abas";
import { useProcessosDaPasta } from "../api/abas-ligadas";
import {
  useAudienciasDaPasta,
  useDocumentosDaProducao,
  useRotuloDaAudiencia,
  type AudienciaDaPasta,
} from "../api/agenda";
import { useAnexos, type Anexo } from "../api/anexos";
import { useBaremaDaPasta, type BaremaDaPasta } from "../api/barema";
import type { Pasta } from "../api/pasta";
import { estiloDoStatus } from "../estilos";
import { dataCurta, dataEHora } from "./formatos";
import {
  compromissos,
  faltando,
  historico,
  proximaProvidencia,
  type Compromisso,
  type Evento,
} from "./resumo-360";

export const AINDA_NAO = "Ainda não disponível nesta versão";

// layout do NM ONE (ClientePastaPage.tsx:233-300, cenário 22)
export function Visao360({ pasta }: { pasta: Pasta }) {
  const barema = useBaremaDaPasta(pasta.id);
  const anexos = useAnexos(pasta.id);
  const tarefas = useTarefasDaPasta(pasta.id);
  const audiencias = useAudienciasDaPasta(pasta.id);
  const consultas = [barema, anexos, tarefas, audiencias];
  if (
    barema.isPending ||
    anexos.isPending ||
    tarefas.isPending ||
    audiencias.isPending
  ) {
    return (
      <Carregando rotulo="Carregando visão da pasta">
        <Esqueleto className="h-40" />
      </Carregando>
    );
  }
  if (
    barema.isError ||
    anexos.isError ||
    tarefas.isError ||
    audiencias.isError
  ) {
    return (
      <EstadoErro
        mensagem="Não foi possível montar a visão da pasta. Confira a conexão e tente de novo."
        aoTentar={() => consultas.forEach((c) => void c.refetch())}
      />
    );
  }
  return (
    <Conteudo
      pasta={pasta}
      barema={barema.data}
      anexos={anexos.data}
      tarefas={tarefas.data}
      audiencias={audiencias.data}
    />
  );
}

function Bloco({ titulo, children }: { titulo: string; children: ReactNode }) {
  return (
    <section className="space-y-2 text-sm">
      <h2 className="font-semibold">{titulo}</h2>
      {children}
    </section>
  );
}

const Vazio = ({ children }: { children: ReactNode }) => (
  <p className="text-muted-foreground">{children}</p>
);

function Par({ rotulo, children }: { rotulo: string; children: ReactNode }) {
  return (
    <div className="flex justify-between gap-2">
      <dt className="text-muted-foreground">{rotulo}</dt>
      <dd className="text-right font-medium">{children}</dd>
    </div>
  );
}

interface Dados {
  pasta: Pasta;
  barema: BaremaDaPasta;
  anexos: Anexo[];
  tarefas: Tarefa[];
  audiencias: AudienciaDaPasta[];
}

function Conteudo({ pasta, barema: b, anexos, tarefas, audiencias }: Dados) {
  return (
    <div className="grid gap-6 lg:grid-cols-3">
      <div className="space-y-6 lg:col-span-2">
        <Bloco titulo="Resumo Inteligente">
          <p>
            Próxima providência:{" "}
            <strong>{proximaProvidencia(b, tarefas)}</strong>
          </p>
          <Contagens pastaId={pasta.id} />
          <ProximaAudiencia audiencia={audiencias[0]} />
          {b.percentual !== undefined && (
            <p className="text-muted-foreground">
              Documentação {b.percentual}% completa
              {b.recebidos === b.total
                ? " — apta para Produção Jurídica."
                : `. Faltam: ${faltando(b)}.`}
            </p>
          )}
        </Bloco>
        <Historico eventos={historico(anexos, tarefas, b)} />
      </div>
      <div className="space-y-6">
        <Bloco titulo="Situação atual">
          <dl className="space-y-1.5">
            <Par rotulo="Status">{estiloDoStatus(pasta.status).rotulo}</Par>
            <Par rotulo="Advogado">{pasta.advogado?.nome ?? "—"}</Par>
            <Par rotulo="Estagiário">{pasta.estagiario?.nome ?? "—"}</Par>
          </dl>
        </Bloco>
        <Compromissos itens={compromissos(tarefas, audiencias)} />
      </div>
    </div>
  );
}

function Historico({ eventos }: { eventos: Evento[] }) {
  return (
    <Bloco titulo="Histórico recente">
      {eventos.length === 0 ? (
        <Vazio>Nenhum evento registrado ainda.</Vazio>
      ) : (
        <ul className="space-y-1.5">
          {eventos.map((e) => (
            <li key={e.id} className="flex justify-between gap-2">
              <span className="truncate">{e.texto}</span>
              <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
                {dataCurta(e.data)}
              </span>
            </li>
          ))}
        </ul>
      )}
    </Bloco>
  );
}

// "N processo(s) · N documento(s) na Produção Jurídica" (ClientePastaPage.tsx:247-252)
function Contagens({ pastaId }: { pastaId: string }) {
  const processos = useProcessosDaPasta(pastaId);
  const documentos = useDocumentosDaProducao(pastaId);
  if (processos.isError || documentos.isError) {
    return <Vazio>Não foi possível contar processos e documentos.</Vazio>;
  }
  if (processos.isPending || documentos.isPending)
    return <Esqueleto className="h-4 w-64" />;
  return (
    <p className="text-muted-foreground tabular-nums">
      {processos.data.length} processo(s) · {documentos.data.length}{" "}
      documento(s) na Produção Jurídica
    </p>
  );
}

function ProximaAudiencia({ audiencia }: { audiencia?: AudienciaDaPasta }) {
  const rotulo = useRotuloDaAudiencia();
  if (audiencia === undefined) return null;
  return (
    <p>
      Próxima audiência:{" "}
      <strong>
        {rotulo(audiencia.tipo)} em {dataEHora(audiencia.dataHora)}
      </strong>
    </p>
  );
}

function Compromissos({ itens }: { itens: Compromisso[] }) {
  return (
    <Bloco titulo="Próximos compromissos">
      {itens.length === 0 ? (
        <Vazio>Nada agendado.</Vazio>
      ) : (
        <ul className="space-y-1.5 text-xs">
          {itens.map((c) => (
            <li
              key={c.id}
              className={c.urgente ? "text-destructive" : undefined}
            >
              <span className="tabular-nums">{dataEHora(c.data)}</span> —{" "}
              {c.texto}
            </li>
          ))}
        </ul>
      )}
    </Bloco>
  );
}
