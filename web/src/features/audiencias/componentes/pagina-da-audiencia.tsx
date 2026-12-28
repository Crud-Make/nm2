import { cn } from "cn";
import { useState, type ReactNode } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useAudiencia } from "../api/audiencias";
import { DATA_POR_EXTENSO } from "../datas";
import { useRotuloDoTipo } from "../api/audiencias";
import { CORES_DO_SEMAFORO, corDoPreparo, type AudienciaDetalhe } from "../rotulos";
import { Acordo } from "./acordo";
import { AnaliseEIa } from "./analise-e-ia";
import { Barema } from "./barema";
import { DadosDaAudiencia } from "./dados-da-audiencia";
import { Documentos } from "./documentos";
import { Icone } from "./icones";
import { PosAudiencia } from "./pos-audiencia";
import { Testemunhas } from "./testemunhas";

const ABAS = [
  { id: "preparacao", rotulo: "Preparação" },
  { id: "testemunhas", rotulo: "Testemunhas" },
  { id: "acordo", rotulo: "Acordo" },
  { id: "documentos", rotulo: "Documentos" },
  { id: "ia", rotulo: "Análise & IA" },
  { id: "pos", rotulo: "Pós-Audiência" },
] as const;

type Aba = (typeof ABAS)[number]["id"];

function Cabecalho({ a }: { a: AudienciaDetalhe }) {
  const tipo = useRotuloDoTipo();
  const cores = CORES_DO_SEMAFORO[a.semaforo.cor];
  return (
    <div className="flex flex-wrap items-start justify-between gap-4">
      <div className="min-w-0">
        <div className="flex flex-wrap items-center gap-2">
          <h1 className="truncate text-base font-semibold">{a.cliente.nome}</h1>
          <span className="rounded border px-1.5 text-xs">{tipo(a.tipo)}</span>
          <span
            className={cn(
              "inline-flex items-center rounded px-1.5 text-xs",
              cores.fundo,
              cores.texto,
            )}
          >
            <span className={cn("mr-1.5 h-1.5 w-1.5 rounded-full", cores.ponto)} />{" "}
            {a.semaforo.rotulo}
          </span>
        </div>
        {a.numeroProcesso !== undefined && (
          <p className="mt-1 font-mono text-xs text-muted-foreground">{a.numeroProcesso}</p>
        )}
        <p className="mt-1.5 text-sm first-letter:uppercase">
          {DATA_POR_EXTENSO.format(new Date(a.dataHora))}
        </p>
      </div>
      <div className="shrink-0 text-right">
        <p className="text-[11px] tracking-wide text-muted-foreground uppercase">Preparação</p>
        <p className={cn("text-2xl font-bold tabular-nums", corDoPreparo(a.preparo))}>
          {a.preparo}%
        </p>
      </div>
    </div>
  );
}

function ConteudoDaAba({ aba, a }: { aba: Aba; a: AudienciaDetalhe }) {
  if (aba === "preparacao") return <Barema a={a} />;
  if (aba === "acordo") return <Acordo id={a.id} acordo={a.acordo} />;
  if (aba === "documentos") return <Documentos a={a} />;
  if (aba === "ia") return <AnaliseEIa id={a.id} tipo={a.tipo} />;
  if (aba === "testemunhas") return <Testemunhas audienciaId={a.id} />;
  return <PosAudiencia id={a.id} pos={a.posAudiencia} />;
}

function Abas({ a }: { a: AudienciaDetalhe }) {
  const [aba, setAba] = useState<Aba>("preparacao");
  return (
    <div>
      <div
        role="tablist"
        className="flex w-full justify-start gap-1 overflow-x-auto rounded-md bg-muted p-1"
      >
        {ABAS.map((x) => (
          <button
            key={x.id}
            type="button"
            role="tab"
            aria-selected={aba === x.id}
            onClick={() => setAba(x.id)}
            className={cn(
              "h-7 shrink-0 rounded px-3 text-xs",
              aba === x.id ? "bg-card text-foreground shadow-sm" : "text-muted-foreground",
            )}
          >
            {x.rotulo}
          </button>
        ))}
      </div>
      <div role="tabpanel" className="pt-4">
        <ConteudoDaAba aba={aba} a={a} />
      </div>
    </div>
  );
}

function Moldura({ aoVoltar, children }: { aoVoltar: () => void; children: ReactNode }) {
  return (
    <main className="min-w-0 space-y-4 px-2 pt-3 pb-4 md:px-4">
      <Button variante="fantasma" className="-ml-2 h-8" onClick={aoVoltar}>
        <Icone nome="voltar" /> Voltar para Audiências
      </Button>
      {children}
    </main>
  );
}

function Conteudo({ id }: { id: string }) {
  const audiencia = useAudiencia(id);
  if (audiencia.isPending) {
    return (
      <Carregando rotulo="Carregando audiência">
        <Esqueleto className="h-20 w-full" />
      </Carregando>
    );
  }
  if (audiencia.isLoadingError) {
    return ehStatus(audiencia.error, 404) ? (
      <p className="text-muted-foreground">Audiência não encontrada.</p>
    ) : (
      <EstadoErro
        mensagem="Não foi possível carregar a audiência. Tente de novo."
        aoTentar={() => void audiencia.refetch()}
      />
    );
  }
  const a = audiencia.data;
  return (
    <>
      <AvisoDeFalha consulta={audiencia} />
      <Cabecalho a={a} />
      <DadosDaAudiencia a={a} />
      <Abas a={a} />
    </>
  );
}

export function PaginaDaAudiencia({ id, aoVoltar }: { id: string; aoVoltar: () => void }) {
  return (
    <Moldura aoVoltar={aoVoltar}>
      <Conteudo id={id} />
    </Moldura>
  );
}
