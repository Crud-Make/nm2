import type { ReactNode } from "react";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useTarefasDaPasta, type Tarefa } from "../api/abas";
import { useAnexos, type Anexo } from "../api/anexos";
import { useBaremaDaPasta, type BaremaDaPasta } from "../api/barema";
import type { Pasta } from "../api/pasta";
import { estiloDoStatus } from "../estilos";
import { dataCurta, dataEHora } from "./formatos";
import {
  compromissos,
  faltando,
  historico,
  primeiraLinha,
  proximaProvidencia,
  type Evento,
} from "./resumo-360";

export const AINDA_NAO = "Ainda não disponível nesta versão";

// layout do NM ONE (ClientePastaPage.tsx:233-300, cenário 22)
export function Visao360({ pasta }: { pasta: Pasta }) {
  const barema = useBaremaDaPasta(pasta.id);
  const anexos = useAnexos(pasta.id);
  const tarefas = useTarefasDaPasta(pasta.id);
  if (barema.isPending || anexos.isPending || tarefas.isPending) {
    return (
      <Carregando rotulo="Carregando visão da pasta">
        <Esqueleto className="h-40" />
      </Carregando>
    );
  }
  if (barema.isError || anexos.isError || tarefas.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível montar a visão da pasta. Confira a conexão e tente de novo."
        aoTentar={() => {
          void barema.refetch();
          void anexos.refetch();
          void tarefas.refetch();
        }}
      />
    );
  }
  return (
    <Conteudo pasta={pasta} barema={barema.data} anexos={anexos.data} tarefas={tarefas.data} />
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
}

function Conteudo({ pasta, barema: b, anexos, tarefas }: Dados) {
  return (
    <div className="grid gap-6 lg:grid-cols-3">
      <div className="space-y-6 lg:col-span-2">
        <Bloco titulo="Resumo Inteligente">
          <p>
            Próxima providência: <strong>{proximaProvidencia(b, tarefas)}</strong>
          </p>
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
        <Compromissos tarefas={compromissos(tarefas)} />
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

function Compromissos({ tarefas: agenda }: { tarefas: (Tarefa & { prazo: string })[] }) {
  return (
    <Bloco titulo="Próximos compromissos">
      {agenda.length === 0 ? (
        <Vazio>Nada agendado.</Vazio>
      ) : (
        <ul className="space-y-1.5 text-xs">
          {agenda.map((t) => (
            <li key={t.id} className={t.fatal ? "text-destructive" : undefined}>
              <span className="tabular-nums">{dataEHora(t.prazo)}</span> —{" "}
              {primeiraLinha(t.descricao)}
            </li>
          ))}
        </ul>
      )}
    </Bloco>
  );
}
