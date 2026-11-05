import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";

import type { EntradaDeAtrasados, ResultadoDeAtrasados } from "../api/calculos";
import { dinheiro, mesBr } from "../formatacao";
import { BaixarMemoria } from "./baixar-memoria";
import { Destaque } from "./campos";

type Props = { entrada: EntradaDeAtrasados; resultado: ResultadoDeAtrasados };

export function ResultadoDosAtrasados({ entrada, resultado: r }: Props) {
  return (
    <div className="space-y-3 rounded-lg border bg-card p-4">
      <Total resultado={r} />

      <Somas resultado={r} />

      <Parcelas resultado={r} />

      {r.avisos.map((a) => (
        <p key={a} className="text-[11px] text-atencao">
          {a}
        </p>
      ))}

      <Criterios resultado={r} />

      <BaixarMemoria entrada={entrada} resultado={r} />
    </div>
  );
}

const COLUNAS = ["Competência", "Devido", "Correção", "Juros", "Atualizado"];

function Parcelas({ resultado: r }: { resultado: ResultadoDeAtrasados }) {
  const [ver, setVer] = useState(false);
  return (
    <div>
      <Button variante="fantasma" className="h-8 px-2" onClick={() => setVer((v) => !v)}>
        {ver ? "▴" : "▾"} Ver as {r.parcelas.length} parcelas
        {r.quantasPrescritas > 0 && ` (${r.quantasPrescritas} prescritas)`}
      </Button>
      {ver && (
        <div className="mt-2 max-h-80 overflow-auto rounded-lg bg-muted/50">
          <TabelaDeParcelas resultado={r} />
        </div>
      )}
    </div>
  );
}

function Somas({ resultado: r }: { resultado: ResultadoDeAtrasados }) {
  return (
    <dl className="grid grid-cols-2 gap-3 lg:grid-cols-4">
      {[
        { rotulo: "Parcelas", v: r.somaOriginalCentavos },
        { rotulo: "Correção", v: r.somaCorrecaoCentavos },
        { rotulo: "Juros", v: r.somaJurosCentavos },
        { rotulo: "Já recebido", v: r.jaRecebidoCentavos },
      ].map((x) => (
        <div key={x.rotulo} className="rounded-lg border p-3">
          <dt className="text-xs text-muted-foreground">{x.rotulo}</dt>
          <dd className="mt-1.5 text-right text-sm font-semibold tabular-nums">{dinheiro(x.v)}</dd>
        </div>
      ))}
    </dl>
  );
}

function Total({ resultado: r }: { resultado: ResultadoDeAtrasados }) {
  const rpv = r.enquadramento === "rpv";
  return (
    <Destaque rotulo="Total devido">
      <p className="mt-1.5 text-2xl font-semibold tabular-nums">
        {dinheiro(r.totalDevidoCentavos)}
      </p>
      <span
        className={cn(
          "mt-2 inline-block rounded-md px-2 py-0.5 text-xs font-medium",
          rpv ? "bg-canal-acento-suave text-canal-acento-texto" : "bg-atencao-fundo text-atencao",
        )}
      >
        {rpv ? "Cabe em RPV" : "Vai por precatório"}
      </span>
      <p className="mt-2 text-[11px] text-muted-foreground tabular-nums">
        Teto da RPV: {dinheiro(r.tetoRpvCentavos)} (60 salários mínimos)
      </p>
    </Destaque>
  );
}

function Criterios({ resultado: r }: { resultado: ResultadoDeAtrasados }) {
  return (
    <details className="rounded-lg bg-muted/50 p-3">
      <summary className="cursor-pointer text-xs font-medium">Critérios aplicados</summary>
      <ul className="mt-2 space-y-1">
        {r.fundamentos.map((f) => (
          <li key={f} className="text-[11px] text-muted-foreground">
            {f}
          </li>
        ))}
        <li className="text-[11px] text-muted-foreground">
          Índices usados até {mesBr(r.indicesAte)}.
        </li>
      </ul>
    </details>
  );
}

function TabelaDeParcelas({ resultado: r }: { resultado: ResultadoDeAtrasados }) {
  return (
    <table className="w-full text-xs tabular-nums">
      <thead className="sticky top-0 bg-muted">
        <tr>
          {COLUNAS.map((h, i) => (
            <th key={h} className={cn("p-2 font-medium", i > 0 ? "text-right" : "text-left")}>
              {h}
            </th>
          ))}
        </tr>
      </thead>
      <tbody className="divide-y">
        {r.parcelas.map((p) => (
          <tr key={p.competencia} className={cn(p.prescrita && "opacity-50")}>
            <td className="p-2">{p.descricao}</td>
            <td className="p-2 text-right">{dinheiro(p.valorOriginalCentavos)}</td>
            <td className="p-2 text-right">{p.prescrita ? "—" : dinheiro(p.correcaoCentavos)}</td>
            <td className="p-2 text-right">{p.prescrita ? "—" : dinheiro(p.jurosCentavos)}</td>
            <td className="p-2 text-right font-medium">
              {p.prescrita ? "prescrita" : dinheiro(p.valorAtualizadoCentavos)}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
