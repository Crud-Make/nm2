import { cn } from "cn";
import { useState, type ReactNode } from "react";

import type { Parecer } from "../api/ligacoes";
import { SugerirTarefa } from "./sugerir-tarefa";

// ordem do NM ONE (ParecerDaLigacao.tsx): o que compromete a leitura, o que foi prometido, o resto
interface Props {
  parecer: Parecer;
  transcricao?: string;
}

export function ParecerDaLigacao({ parecer, transcricao }: Props) {
  const prometido = parecer.oQueFoiPrometido ?? [];
  return (
    <div className="space-y-3">
      {parecer.assunto && <p className="text-sm font-medium">{parecer.assunto}</p>}
      {parecer.limitacao && (
        <p className="rounded-md border-l-2 border-l-atencao bg-atencao-fundo px-3 py-2 text-xs">
          {parecer.limitacao}
        </p>
      )}
      {prometido.length > 0 && (
        <Bloco titulo="O escritório se comprometeu a" destaque>
          <ul className="space-y-1.5">
            {prometido.map((p, i) => (
              <li key={i} className="text-sm">
                {p.oQue}
                {p.quando && <span className="text-muted-foreground"> · {p.quando}</span>}
                <SugerirTarefa promessa={p.oQue} />
              </li>
            ))}
          </ul>
        </Bloco>
      )}
      {parecer.precisaDeAtencao === true && (
        <p className="text-xs font-medium text-atencao">Precisa de atenção</p>
      )}
      <Fatos parecer={parecer} />
      {transcricao && <Transcricao texto={transcricao} />}
    </div>
  );
}

// o resto do parecer, cada campo só quando veio preenchido
function Fatos({ parecer }: { parecer: Parecer }) {
  return (
    <>
      {parecer.resumo && (
        <Bloco titulo="O que foi essa ligação">
          <p className="text-sm leading-relaxed">{parecer.resumo}</p>
          {parecer.oQueOClienteQueria && (
            <p className="mt-2 text-xs text-muted-foreground">
              O cliente procurou por: {parecer.oQueOClienteQueria}
            </p>
          )}
        </Bloco>
      )}
      <div className="grid gap-3 sm:grid-cols-2">
        <Lista titulo="Documentos pendentes" itens={parecer.documentosPendentes} />
        <Lista titulo="Prazos e datas citados" itens={parecer.prazosOuDatasCitados} />
        <Lista titulo="Valores citados" itens={parecer.valoresCitados} />
        {parecer.estadoDoCliente && (
          <Bloco titulo="Como o cliente estava">
            <p className="text-sm">{parecer.estadoDoCliente}</p>
          </Bloco>
        )}
      </div>
      <Qualificacao q={parecer.qualificacao} />
      {parecer.proximoPassoSugerido && (
        <Bloco titulo="Próximo passo sugerido">
          <p className="text-sm">{parecer.proximoPassoSugerido}</p>
        </Bloco>
      )}
    </>
  );
}

// BANT do NM ONE (SalesAnalysisResult.tsx); só o que o cliente disse
function Qualificacao({ q }: { q?: Parecer["qualificacao"] }) {
  if (q === undefined) return null;
  const linhas: [string, string | undefined][] = [
    ["Orçamento", q.orcamento],
    ["Quem decide", q.decisor],
    ["Necessidade", q.necessidade],
    ["Prazo", q.prazo],
  ];
  return (
    <Bloco titulo="Qualificação">
      <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
        {linhas.map(([rotulo, valor]) => (
          <div key={rotulo} className="contents">
            <dt className="text-muted-foreground">{rotulo}</dt>
            <dd>{valor ?? "não foi dito"}</dd>
          </div>
        ))}
      </dl>
    </Bloco>
  );
}

function Bloco(p: { titulo: string; destaque?: boolean; children: ReactNode }) {
  return (
    <section
      className={cn("rounded-md bg-muted px-3 py-2", p.destaque && "border-l-2 border-l-marca")}
    >
      <h4 className="mb-1.5 text-xs text-muted-foreground">{p.titulo}</h4>
      {p.children}
    </section>
  );
}

function Lista({ titulo, itens }: { titulo: string; itens?: string[] }) {
  if (itens === undefined || itens.length === 0) return null;
  return (
    <Bloco titulo={titulo}>
      <ul className="space-y-1 text-sm tabular-nums">
        {itens.map((x, i) => (
          <li key={i}>{x}</li>
        ))}
      </ul>
    </Bloco>
  );
}

function Transcricao({ texto }: { texto: string }) {
  const [aberta, setAberta] = useState(false);
  return (
    <div>
      <button
        type="button"
        aria-expanded={aberta}
        onClick={() => setAberta((v) => !v)}
        className="text-xs text-texto-2 underline-offset-2 hover:underline"
      >
        {aberta ? "Esconder a transcrição" : "Ver a transcrição"}
      </button>
      {aberta && <p className="mt-2 text-xs leading-relaxed whitespace-pre-line">{texto}</p>}
    </div>
  );
}
