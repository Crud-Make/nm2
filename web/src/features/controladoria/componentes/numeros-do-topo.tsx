import { cn } from "cn";

import { useResumo } from "../api/clientes";
import { Icone, type NomeDoIcone } from "./icones";

export type Foco = "todos" | "ativas" | "documentos" | "audiencia" | "prazo";

// cada número é um recorte clicável da lista; clicar de novo no ativo volta a todos
// (spec 071, cenário 1; NM ONE ControladoriaPage.tsx:400-411)
export function NumerosDoTopo({
  foco,
  aoFocar,
}: {
  foco: Foco;
  aoFocar: (foco: Foco) => void;
}) {
  const { data } = useResumo();
  const alternar = (alvo: Foco) => aoFocar(foco === alvo ? "todos" : alvo);
  const numeros: {
    foco: Foco;
    icone: NomeDoIcone;
    rotulo: string;
    valor?: number;
  }[] = [
    { foco: "todos", icone: "pessoas", rotulo: "clientes", valor: data?.total },
    {
      foco: "ativas",
      icone: "pastaAberta",
      rotulo: "pastas ativas",
      valor: data?.ativas,
    },
    {
      foco: "documentos",
      icone: "arquivoAlerta",
      rotulo: "documentos pendentes",
      valor: data?.documentosPendentes,
    },
    {
      foco: "audiencia",
      icone: "agendaRelogio",
      rotulo: "com audiência marcada",
      valor: data?.audienciaMarcada,
    },
    {
      foco: "prazo",
      icone: "alarme",
      rotulo: "prazos fatais",
      valor: data?.prazosFatais,
    },
  ];
  return (
    <div className="flex flex-wrap items-center gap-x-5 gap-y-2 text-xs text-muted-foreground">
      {numeros.map((n) => (
        <Numero
          key={n.foco}
          icone={n.icone}
          rotulo={n.rotulo}
          valor={n.valor}
          ativo={foco === n.foco}
          urgente={n.foco === "prazo" && (n.valor ?? 0) > 0}
          aoClicar={() =>
            n.foco === "todos" ? aoFocar("todos") : alternar(n.foco)
          }
        />
      ))}
    </div>
  );
}

interface PropsDoNumero {
  icone: NomeDoIcone;
  rotulo: string;
  valor: number | undefined;
  ativo: boolean;
  urgente: boolean;
  aoClicar: () => void;
}

function Numero({
  icone,
  rotulo,
  valor,
  ativo,
  urgente,
  aoClicar,
}: PropsDoNumero) {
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
      <Icone
        nome={icone}
        classe={cn("size-3.5 shrink-0", urgente && "text-destructive")}
      />
      <span
        className={cn(
          "font-semibold tabular-nums",
          urgente ? "text-destructive" : "text-foreground",
        )}
      >
        {valor ?? "—"}
      </span>
      {rotulo}
    </button>
  );
}
