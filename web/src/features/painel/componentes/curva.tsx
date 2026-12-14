import { useState } from "react";

import type { PainelEmpresarial } from "../api/painel";
import {
  curvaVazia,
  desenharCurva,
  diaPorExtenso,
  dinheiro,
  palavraDoPeriodo,
  rotuloEixo,
  type PontoDaCurva,
} from "../formatacao";
import { Bloco } from "./pecas";

function subtitulo(dados: PainelEmpresarial): string {
  const anterior = dados.periodo === "semanal" ? "a semana anterior" : "o mês anterior";
  if (dados.curva.alvoCentavos === null) {
    return `Dinheiro acumulado dia a dia · a linha clara é ${anterior}`;
  }
  const entrou = dinheiro(dados.entrou.centavos);
  const alvo = dinheiro(dados.curva.alvoCentavos);
  return `Entrou ${entrou} de ${alvo} · a linha clara é ${anterior}`;
}

function Vazio() {
  return (
    <div className="py-12 text-center">
      <p className="text-sm text-muted-foreground">
        Nenhum pagamento registrado neste período nem no anterior.
      </p>
      <p className="mt-1.5 text-xs text-muted-foreground">
        A curva começa a subir assim que uma parcela for baixada no Financeiro.
      </p>
    </div>
  );
}

function Dica({ ponto }: { ponto: PontoDaCurva }) {
  return (
    <div
      className="pointer-events-none absolute top-2 z-10 min-w-40 rounded-lg border bg-card px-3 py-2 text-xs shadow-flutuante"
      style={{ left: `${ponto.x}%`, transform: ponto.x > 70 ? "translateX(-100%)" : undefined }}
    >
      <p className="font-medium">{diaPorExtenso(ponto.data)}</p>
      {ponto.acumulado !== null && (
        <p className="tabular-nums">Acumulado {dinheiro(ponto.acumulado)}</p>
      )}
      <p className="text-muted-foreground tabular-nums">
        Período anterior {dinheiro(ponto.anterior)}
      </p>
    </div>
  );
}

function Eixo({
  pontos,
  periodo,
}: {
  pontos: PontoDaCurva[];
  periodo: PainelEmpresarial["periodo"];
}) {
  const indices =
    pontos.length <= 8
      ? pontos.map((_, i) => i)
      : [0, Math.floor((pontos.length - 1) / 2), pontos.length - 1];
  return (
    <div className="mt-1 flex justify-between text-[11px] text-muted-foreground tabular-nums">
      {indices.map((i) => {
        const ponto = pontos[i];
        return ponto === undefined ? null : (
          <span key={ponto.data}>{rotuloEixo(ponto.data, periodo)}</span>
        );
      })}
    </div>
  );
}

function Linhas({ desenho }: { desenho: ReturnType<typeof desenharCurva> }) {
  return (
    <>
      {desenho.yMeta !== null && (
        <line
          x1="0"
          x2="100"
          y1={desenho.yMeta}
          y2={desenho.yMeta}
          className="stroke-primary"
          strokeDasharray="2 1.5"
          strokeWidth="0.6"
        />
      )}
      <path
        d={desenho.anterior}
        fill="none"
        className="stroke-muted-foreground"
        strokeDasharray="1.5 1.2"
        strokeWidth="0.8"
      />
      {desenho.area !== null && <path d={desenho.area} className="fill-canal-acento-suave" />}
      {desenho.linha !== null && (
        <path d={desenho.linha} fill="none" className="stroke-primary" strokeWidth="0.9" />
      )}
    </>
  );
}

function Tracos({
  desenho,
  rotulo,
  aoEntrar,
  aoSair,
}: {
  desenho: ReturnType<typeof desenharCurva>;
  rotulo: string;
  aoEntrar: (indice: number) => void;
  aoSair: () => void;
}) {
  const largura = 100 / Math.max(desenho.pontos.length, 1);
  return (
    <svg viewBox="0 0 100 100" className="h-62 w-full" role="img" aria-label={rotulo}>
      <Linhas desenho={desenho} />
      {desenho.pontos.map((ponto, i) => (
        <rect
          key={ponto.data}
          x={i * largura}
          y="0"
          width={largura}
          height="100"
          fill="transparent"
          onMouseEnter={() => aoEntrar(i)}
          onMouseLeave={aoSair}
        />
      ))}
    </svg>
  );
}

function Grafico({ dados }: { dados: PainelEmpresarial }) {
  const desenho = desenharCurva(dados.curva.dias, dados.curva.alvoCentavos);
  const [indice, setIndice] = useState<number | null>(null);
  const ativo = indice === null ? undefined : desenho.pontos[indice];
  const rotulo =
    dados.curva.alvoCentavos === null
      ? "Curva do período"
      : `Curva do período, meta ${dinheiro(dados.curva.alvoCentavos)}`;
  return (
    <div className="flex gap-2">
      <div className="flex h-62 w-14 shrink-0 flex-col justify-between text-right text-[11px] text-muted-foreground tabular-nums">
        <span>{dinheiro(desenho.max).replace("R$ ", "")}</span>
        <span>0,00</span>
      </div>
      <div className="relative min-w-0 flex-1">
        <Tracos
          desenho={desenho}
          rotulo={rotulo}
          aoEntrar={setIndice}
          aoSair={() => setIndice(null)}
        />
        <Eixo pontos={desenho.pontos} periodo={dados.periodo} />
        {ativo !== undefined && <Dica ponto={ativo} />}
      </div>
    </div>
  );
}

export function CurvaDaMeta({ dados }: { dados: PainelEmpresarial }) {
  const pct = dados.curva.pctMeta;
  return (
    <Bloco
      className="h-full"
      icone="alvo"
      titulo={`Caminho até a meta da ${palavraDoPeriodo(dados.periodo)}`}
      subtitulo={subtitulo(dados)}
      acao={
        pct === null ? undefined : (
          <span className="inline-flex h-8 items-center rounded-lg bg-primary/10 px-2.5 text-lg font-medium text-primary tabular-nums">
            {pct}%
          </span>
        )
      }
    >
      {curvaVazia(dados.curva.dias) ? <Vazio /> : <Grafico dados={dados} />}
    </Bloco>
  );
}
