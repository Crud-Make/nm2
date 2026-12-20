import { cn } from "cn";

import type { CampoDoCalculo } from "../../api/planilha";
import { CampoInteiro } from "./campos-do-calculo";
import type { ValorSimples } from "./valores";

type Props = {
  campos: CampoDoCalculo[];
  idDe: (chave: string) => string;
  valorDe: (chave: string) => ValorSimples;
  erroDe: (chave: string) => string | undefined;
  aoMudar: (chave: string, v: ValorSimples) => void;
  linha?: number;
  className?: string;
};

const PARTES = ["Anos", "Meses", "Dias"];

// "Pena aplicada (anos)" -> "Pena aplicada": o título da linha, lido também antes de cada campo
function nomeDaPena(campos: CampoDoCalculo[]): string {
  const nome = (campos[0]?.rotulo ?? "").replace(/[\s,(—-]*anos\)?\s*$/i, "");
  return nome === "" ? "Pena" : nome;
}

// pena em anos, meses e dias lado a lado, numa linha só (criminal.md §1.1)
export function PenaEmLinha({ campos, idDe, valorDe, erroDe, aoMudar, linha, className }: Props) {
  const nome = nomeDaPena(campos);
  return (
    <div role="group" aria-label={nome} className={cn("space-y-1.5", className)}>
      <p aria-hidden className="text-xs font-medium">
        {nome}
        {campos.some((c) => c.obrigatorio) && (
          <span className="text-muted-foreground"> (obrigatório)</span>
        )}
      </p>
      <div
        className={cn(
          "grid max-w-xs items-end gap-2",
          campos.length === 3 ? "grid-cols-3" : "grid-cols-2",
        )}
      >
        {campos.map((c, i) => (
          <CampoInteiro
            key={c.chave}
            // o "(obrigatório)" já vai no título da pena; o envio segue o catálogo
            campo={{ ...c, obrigatorio: false }}
            rotulo={PARTES[i]}
            contexto={nome}
            id={idDe(c.chave)}
            valor={valorDe(c.chave)}
            erro={erroDe(c.chave)}
            aoMudar={(v) => aoMudar(c.chave, v)}
            linha={linha}
          />
        ))}
      </div>
    </div>
  );
}
