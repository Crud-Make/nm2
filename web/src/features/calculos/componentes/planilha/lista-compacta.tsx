import { cn } from "cn";
import type { CSSProperties } from "react";

import { Button } from "@/ui/button";

import type { CampoDoCalculo } from "../../api/planilha";
import { agruparCampos } from "./agrupar";
import { rotuloVisivel } from "./campos-do-calculo";
import { ItemDaLinha, ehLargo, ligacaoDa } from "./item-da-linha";
import type { Erros, Linha } from "./valores";

/*
 * Lista por competência (histórico salarial, horas extras do mês, 13º pagos, TRCT): até quatro
 * campos sem caixa de marcar viram uma tabela, com o cabeçalho uma vez só. No celular o
 * cabeçalho some e cada linha mostra os rótulos; opção e texto ocupam a linha inteira.
 */
const MAXIMO_DE_COLUNAS = 4;

export function ehCompacta(campo: CampoDoCalculo): boolean {
  const itens = campo.itens ?? [];
  return (
    itens.length > 0 &&
    itens.length <= MAXIMO_DE_COLUNAS &&
    itens.every((i) => i.tipo !== "booleano" && i.tipo !== "lista" && i.condicao === undefined) &&
    agruparCampos(itens).every((p) => p.tipo === "campo")
  );
}

// no celular, mês e data têm largura mínima para "01/2025" e "31/12/2025" caberem inteiros
function pesoNoCelular(item: CampoDoCalculo): string {
  if (item.tipo === "data") return "minmax(6.5rem,1.4fr)";
  if (item.tipo === "mes") return "minmax(4.75rem,1.2fr)";
  return "minmax(0,1fr)";
}

function grade(itens: CampoDoCalculo[]): CSSProperties {
  const estilo: Record<string, string> = {
    "--colunas": itens.map((i) => `minmax(0,${ehLargo(i) ? 2 : 1}fr)`).join(" "),
    "--colunas-celular": itens.some(ehLargo)
      ? "repeat(2,minmax(0,1fr))"
      : itens.map(pesoNoCelular).join(" "),
  };
  return estilo;
}

const GRADE =
  "grid min-w-0 flex-1 items-end grid-cols-(--colunas-celular) gap-2 sm:grid-cols-(--colunas) sm:items-start";
const BOTAO = "w-9 shrink-0 sm:w-20";

export function CabecalhoCompacto({ campo }: { campo: CampoDoCalculo }) {
  const itens = campo.itens ?? [];
  return (
    <div aria-hidden className="hidden items-end gap-2 sm:flex">
      <span className="w-5 shrink-0" />
      <div className={GRADE} style={grade(itens)}>
        {itens.map((i) => (
          <span key={i.chave} className="text-[11px] font-medium text-muted-foreground">
            {rotuloVisivel(i)}
            {i.obrigatorio && <span className="font-normal"> *</span>}
          </span>
        ))}
      </div>
      <span className={BOTAO} />
    </div>
  );
}

// a ajuda de cada coluna vai uma vez, embaixo do título da lista
export function AjudaDosItens({ campo }: { campo: CampoDoCalculo }) {
  const comAjuda = (campo.itens ?? []).filter((i) => i.ajuda !== undefined);
  if (comAjuda.length === 0) return null;
  return (
    <ul className="space-y-0.5 text-[11px] text-muted-foreground">
      {comAjuda.map((i) => (
        <li key={i.chave}>
          {i.rotulo}: {i.ajuda}
        </li>
      ))}
    </ul>
  );
}

type Props = {
  campo: CampoDoCalculo;
  indice: number;
  linha: Linha;
  erros: Erros;
  aoMudar: (l: Linha) => void;
  aoRemover: () => void;
};

export function LinhaCompacta(p: Props) {
  const itens = p.campo.itens ?? [];
  const lig = ligacaoDa(p);
  const erroDaLinha = p.erros[`${p.campo.chave}[${p.indice}]`];
  return (
    <div className="flex items-start gap-2 border-b border-border/60 pb-2 sm:border-0 sm:pb-0">
      <span aria-hidden className="w-5 shrink-0 pt-2.5 text-xs text-muted-foreground tabular-nums">
        {p.indice + 1}
      </span>
      <div className="min-w-0 flex-1 space-y-1">
        <div className={GRADE} style={grade(itens)}>
          {itens.map((i) => (
            <ItemDaLinha
              key={i.chave}
              item={i}
              lig={lig}
              compacto
              className={cn(ehLargo(i) && "col-span-2 sm:col-span-1")}
            />
          ))}
        </div>
        {erroDaLinha !== undefined && <p className="text-xs text-destructive">{erroDaLinha}</p>}
      </div>
      <Button
        variante="fantasma"
        className={cn("h-9 px-0 text-xs", BOTAO)}
        aria-label={`Remover linha ${p.indice + 1}`}
        onClick={p.aoRemover}
      >
        <span aria-hidden className="text-base sm:hidden">
          ×
        </span>
        <span aria-hidden className="hidden sm:inline">
          Remover
        </span>
      </Button>
    </div>
  );
}
