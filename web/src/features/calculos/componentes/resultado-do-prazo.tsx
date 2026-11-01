import { useState } from "react";

import { Button } from "@/ui/button";

import type { ResultadoDePrazo } from "../api/calculos";
import { dataBr, diaDaSemana } from "../formatacao";
import { Destaque, Recuado } from "./campos";

export function ResultadoDoPrazo({ resultado }: { resultado: ResultadoDePrazo }) {
  return (
    <div className="space-y-3 rounded-lg border bg-card p-4">
      <Destaque rotulo="Vence em">
        <p className="mt-1.5 text-2xl font-semibold tabular-nums">{dataBr(resultado.vencimento)}</p>
        <p className="mt-1 text-xs text-muted-foreground capitalize">
          {diaDaSemana(resultado.vencimento)}
        </p>
      </Destaque>

      <div>
        <h3 className="mb-2 text-sm font-semibold">Como chegamos nessa data</h3>
        <ol className="space-y-1.5">
          {resultado.passos.map((p, i) => (
            <li key={i}>
              <Recuado className="p-2.5">
                <div className="flex flex-wrap items-baseline gap-2">
                  <span className="text-xs text-muted-foreground">{p.rotulo}</span>
                  <span className="ml-auto text-sm font-medium tabular-nums">{p.valor}</span>
                </div>
                {p.fundamento !== undefined && (
                  <p className="mt-1 text-[11px] text-muted-foreground">{p.fundamento}</p>
                )}
              </Recuado>
            </li>
          ))}
        </ol>
      </div>

      <DiasPulados dias={resultado.diasPulados} />

      {resultado.avisos.map((a) => (
        <p key={a} className="text-[11px] text-muted-foreground">
          {a}
        </p>
      ))}
    </div>
  );
}

function DiasPulados({ dias }: { dias: ResultadoDePrazo["diasPulados"] }) {
  const [verPulados, setVerPulados] = useState(false);
  if (dias.length === 0) return null;
  return (
    <div>
      <Button variante="fantasma" className="h-8 px-2" onClick={() => setVerPulados((v) => !v)}>
        {verPulados ? "▴" : "▾"} {dias.length} dias não contados
      </Button>
      {verPulados && (
        <Recuado className="mt-2 max-h-52 overflow-y-auto">
          <ul className="space-y-1 text-xs">
            {dias.map((d) => (
              <li key={d.data + d.nome} className="flex gap-2 tabular-nums">
                <span className="w-20 shrink-0 text-muted-foreground">{dataBr(d.data)}</span>
                <span>{d.nome}</span>
              </li>
            ))}
          </ul>
        </Recuado>
      )}
    </div>
  );
}
