import { cn } from "cn";

import { variacao } from "../semana";

interface Props {
  rotulo: string;
  valor: number | null;
  antes?: number;
  bom?: "subir" | "descer" | "neutro";
}

function tomDa(v: number, bom: Props["bom"]): string {
  if (v === 0 || bom === "neutro") return "text-muted-foreground";
  return v > 0 === (bom === "subir") ? "text-canal-acento-texto" : "text-atencao";
}

export function Indicador({ rotulo, valor, antes, bom = "subir" }: Props) {
  const v = valor !== null && antes !== undefined ? variacao(valor, antes) : null;
  return (
    <div className="rounded-md bg-muted p-3">
      <p className="truncate text-xs text-muted-foreground">{rotulo}</p>
      {valor === null ? (
        <p className="mt-1.5 text-xs text-muted-foreground">Ainda não disponível</p>
      ) : (
        <div className="mt-1.5 flex items-baseline gap-2">
          <span className="text-lg leading-none font-semibold tabular-nums">
            {valor.toLocaleString("pt-BR")}
          </span>
          {v !== null && (
            <span className={cn("text-[11px] tabular-nums", tomDa(v, bom))}>
              {v > 0 ? "+" : v < 0 ? "−" : ""}
              {Math.abs(v)}%
            </span>
          )}
        </div>
      )}
    </div>
  );
}
