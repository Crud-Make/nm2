import { cn } from "cn";

import { useResumo } from "../api/clientes";
import { Icone, type NomeDoIcone } from "./icones";

export type Foco = "todos" | "ativas";

const NAO_DISPONIVEL = "ainda não disponível";

// cada número é um recorte clicável da lista (spec 031, cenário 4); os que dependem do barema e de
// módulos que não chegaram mostram "—" e não filtram
export function NumerosDoTopo({ foco, aoFocar }: { foco: Foco; aoFocar: (foco: Foco) => void }) {
  const { data } = useResumo();
  return (
    <div className="flex flex-wrap items-center gap-x-5 gap-y-2 text-xs text-muted-foreground">
      <Numero
        icone="pessoas"
        rotulo="clientes"
        valor={data?.total}
        ativo={foco === "todos"}
        aoClicar={() => aoFocar("todos")}
      />
      <Numero
        icone="pastaAberta"
        rotulo="pastas ativas"
        valor={data?.ativas}
        ativo={foco === "ativas"}
        aoClicar={() => aoFocar(foco === "ativas" ? "todos" : "ativas")}
      />
      <Indisponivel icone="arquivoAlerta" rotulo="documentos pendentes" />
      <Indisponivel icone="agendaRelogio" rotulo="com audiência marcada" />
      <Indisponivel icone="alarme" rotulo="prazos fatais" />
    </div>
  );
}

interface PropsDoNumero {
  icone: NomeDoIcone;
  rotulo: string;
  valor: number | undefined;
  ativo: boolean;
  aoClicar: () => void;
}

function Numero({ icone, rotulo, valor, ativo, aoClicar }: PropsDoNumero) {
  return (
    <button
      type="button"
      aria-pressed={ativo}
      onClick={aoClicar}
      className={cn(
        "flex items-center gap-1.5 rounded-md px-1.5 py-1 hover:bg-pairar",
        ativo && "bg-canal-acento-suave text-primary",
      )}
    >
      <Icone nome={icone} classe="size-3.5 shrink-0" />
      <span className="font-semibold text-foreground tabular-nums">{valor ?? "—"}</span>
      {rotulo}
    </button>
  );
}

function Indisponivel({ icone, rotulo }: { icone: NomeDoIcone; rotulo: string }) {
  return (
    <span className="flex items-center gap-1.5 px-1.5 py-1" title={NAO_DISPONIVEL}>
      <Icone nome={icone} classe="size-3.5 shrink-0" />
      <span className="font-semibold tabular-nums">—</span>
      {rotulo}
      <span className="sr-only">: {NAO_DISPONIVEL}</span>
    </span>
  );
}
