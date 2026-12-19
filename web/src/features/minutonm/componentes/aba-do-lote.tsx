import { cn } from "cn";
import { useState } from "react";

import type { TipoDeLote } from "../api/lotes";
import { PedirAnalise } from "./pedir-analise";
import { PedirLote } from "./pedir-lote";
import { PedirMalaDireta } from "./pedir-mala-direta";

const TIPOS: { tipo: TipoDeLote; rotulo: string; dica: string }[] = [
  {
    tipo: "minuta",
    rotulo: "Minuta com molde",
    dica: "a mesma peça para vários clientes",
  },
  {
    tipo: "analise",
    rotulo: "Análise em lote",
    dica: "as mesmas perguntas para vários processos",
  },
  {
    tipo: "mala_direta",
    rotulo: "Mala direta",
    dica: "um documento por linha da planilha",
  },
];

// aba Lote: o tipo escolhe o formulário (spec 056-F)
export function AbaDoLote({
  aoAbrirLote,
}: {
  aoAbrirLote: (loteId: string) => void;
}) {
  const [tipo, setTipo] = useState<TipoDeLote>("minuta");
  return (
    <section aria-labelledby="titulo-lote" className="space-y-4">
      <h2 id="titulo-lote" className="text-base font-semibold">
        Gerar em lote
      </h2>
      <fieldset className="space-y-1">
        <legend className="sr-only">Tipo de lote</legend>
        <div className="flex flex-wrap gap-x-6 gap-y-2">
          {TIPOS.map((t) => (
            <label
              key={t.tipo}
              className="flex cursor-pointer items-start gap-2 text-sm"
            >
              <input
                type="radio"
                name="tipo-de-lote"
                className="mt-1"
                checked={tipo === t.tipo}
                onChange={() => setTipo(t.tipo)}
              />
              <span>
                <span className={cn(tipo === t.tipo && "font-medium")}>
                  {t.rotulo}
                </span>
                <span className="block text-muted-foreground">{t.dica}</span>
              </span>
            </label>
          ))}
        </div>
      </fieldset>
      {tipo === "minuta" && <PedirLote aoCriar={aoAbrirLote} />}
      {tipo === "analise" && <PedirAnalise aoCriar={aoAbrirLote} />}
      {tipo === "mala_direta" && <PedirMalaDireta aoCriar={aoAbrirLote} />}
    </section>
  );
}
