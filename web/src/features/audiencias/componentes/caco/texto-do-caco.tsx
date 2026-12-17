import type { CSSProperties } from "react";

import type { PreparoDaAudiencia } from "../../api/preparo-ia";
import { useMenosMovimento } from "./movimento";
import "./caco.css";

// ~1,5 s para o texto todo: o passo entre linhas encolhe quando o resultado é longo
const TOTAL_MS = 1200;
const PASSO_MAXIMO_MS = 140;

function contarLinhas(p: PreparoDaAudiencia): number {
  return 1 + p.paragrafos.length + p.blocos.reduce((n, b) => n + 1 + b.itens.length, 0);
}

function useLinha(p: PreparoDaAudiencia) {
  const parado = useMenosMovimento();
  const passo = Math.min(PASSO_MAXIMO_MS, TOTAL_MS / contarLinhas(p));
  let ordem = 0;
  // cada chamada é a próxima linha na ordem de leitura; sem movimento, nada de classe nem atraso
  return (classe: "caco-linha" | "caco-bloco" = "caco-linha") => {
    const atraso = ordem++ * passo;
    if (parado) return {};
    const style: CSSProperties = { animationDelay: `${Math.round(atraso)}ms` };
    return { className: classe, style };
  };
}

function juntar(linha: { className?: string; style?: CSSProperties }, classe: string) {
  return { ...linha, className: [linha.className, classe].filter(Boolean).join(" ") };
}

// spec 080, item 7: o resultado se escreve na tela linha a linha e continua texto normal, selecionável
export function TextoDoCaco({ p }: { p: PreparoDaAudiencia }) {
  const linha = useLinha(p);
  return (
    <div className="space-y-3 text-(--caco-texto)">
      <h4 {...juntar(linha(), "text-base leading-snug font-semibold")}>{p.titulo}</h4>
      <div className="space-y-2 text-sm leading-relaxed">
        {p.paragrafos.map((t, i) => (
          <p key={i} {...linha()}>
            {t}
          </p>
        ))}
      </div>
      {p.blocos.map((b) => (
        <section key={b.titulo} className="space-y-1">
          <h5
            {...juntar(
              linha("caco-bloco"),
              "text-xs font-semibold tracking-wide text-(--caco-azul) uppercase",
            )}
          >
            {b.titulo}
          </h5>
          <ul className="list-disc space-y-1 pl-5 text-sm leading-relaxed marker:text-(--caco-azul)">
            {b.itens.map((t, i) => (
              <li key={i} {...linha()}>
                {t}
              </li>
            ))}
          </ul>
        </section>
      ))}
      {p.aviso !== null && (
        <p className="border-t border-(--caco-borda) pt-2 text-xs text-(--caco-suave)">{p.aviso}</p>
      )}
    </div>
  );
}

export const ASSINATURA = "Preparado pelo Caco — revisar antes de usar";
