import { useDeferredValue, useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useBuscaDeProcessos } from "../../api/planilha";
import { numeroCnj } from "../../formatacao";
import type { Vinculo } from "./use-planilha";

type Props = { vinculo: Vinculo | null; aoEscolher: (v: Vinculo | null) => void };

// opcional: o processo do cálculo, para depois anexar o arquivo na pasta do cliente
export function SeletorDeProcesso({ vinculo, aoEscolher }: Props) {
  const [busca, setBusca] = useState("");
  if (vinculo !== null) {
    return (
      <div className="flex items-center justify-between gap-3 text-sm">
        <p className="min-w-0 truncate tabular-nums">
          <span className="text-xs text-muted-foreground">Processo: </span>
          {vinculo.rotulo}
        </p>
        <Button variante="fantasma" className="h-8 px-2 text-xs" onClick={() => aoEscolher(null)}>
          Tirar o processo
        </Button>
      </div>
    );
  }
  return (
    <div className="max-w-xl space-y-1.5">
      <Label htmlFor="calculo-processo" className="text-xs">
        Buscar o processo (opcional)
      </Label>
      <Input
        id="calculo-processo"
        value={busca}
        onChange={(e) => setBusca(e.target.value)}
        placeholder="Parte do número ou da parte contrária"
        className="h-9"
      />
      <Resultados busca={busca} aoEscolher={aoEscolher} />
    </div>
  );
}

type Processo = NonNullable<ReturnType<typeof useBuscaDeProcessos>["data"]>[number];

function Resultados({ busca, aoEscolher }: { busca: string; aoEscolher: Props["aoEscolher"] }) {
  const termo = useDeferredValue(busca);
  const processos = useBuscaDeProcessos(termo);
  const nota = (texto: string, cor = "text-muted-foreground") => (
    <p className={`text-[11px] ${cor}`}>{texto}</p>
  );
  if (termo.trim().length < 3)
    return nota("Sem processo, o cálculo não vai para a pasta do cliente.");
  if (processos.isPending) return nota("Buscando processos...");
  if (processos.isError) {
    return nota("Não foi possível buscar os processos. Tente de novo.", "text-destructive");
  }
  if (processos.data.length === 0) return nota(`Nenhum processo com “${termo.trim()}”.`);
  return (
    <ul className="divide-y rounded-lg border">
      {processos.data.map((pr) => (
        <ItemDoProcesso key={pr.id} processo={pr} aoEscolher={aoEscolher} />
      ))}
    </ul>
  );
}

function ItemDoProcesso({
  processo: pr,
  aoEscolher,
}: {
  processo: Processo;
  aoEscolher: Props["aoEscolher"];
}) {
  const rotulo = [numeroCnj(pr.numeroCnj), pr.cliente?.nome].filter(Boolean).join(" · ");
  return (
    <li>
      <button
        type="button"
        onClick={() => aoEscolher({ processoId: pr.id, clienteId: pr.cliente?.id ?? null, rotulo })}
        className="w-full px-3 py-2 text-left text-sm tabular-nums hover:bg-pairar"
      >
        {rotulo}
        {pr.parteContraria !== undefined && (
          <span className="block text-[11px] text-muted-foreground">
            contra {pr.parteContraria}
          </span>
        )}
      </button>
    </li>
  );
}
