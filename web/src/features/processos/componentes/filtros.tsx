import { useEffect, useState } from "react";

import { Input } from "@/ui/input";

import type { BuscaDeProcessos } from "../busca";
import { SITUACOES } from "../formatacao";

const ATRASO_DA_BUSCA = 300;

interface Props {
  busca: BuscaDeProcessos;
  aoMudar: (mudanca: Partial<BuscaDeProcessos>) => void;
}

const SELECAO =
  "h-9 rounded-lg border border-input bg-card px-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";

export function FiltrosDeProcessos({ busca, aoMudar }: Props) {
  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 px-2 text-sm">
      <CampoDeBusca inicial={busca.busca ?? ""} aoBuscar={(b) => aoMudar({ busca: b })} />
      <select
        aria-label="Situação"
        className={SELECAO}
        value={busca.situacao ?? ""}
        onChange={(e) => aoMudar({ situacao: SITUACOES.find(([s]) => s === e.target.value)?.[0] })}
      >
        <option value="">Todas as situações</option>
        {SITUACOES.map(([valor, rotulo]) => (
          <option key={valor} value={valor}>
            {rotulo}
          </option>
        ))}
      </select>
      <Marcador
        rotulo="Parados há mais de 31 dias"
        ligado={busca.parado === 1}
        aoMudar={(ligado) => aoMudar({ parado: ligado ? 1 : undefined })}
      />
      <Marcador
        rotulo="Sem cliente"
        ligado={busca.semCliente === 1}
        aoMudar={(ligado) => aoMudar({ semCliente: ligado ? 1 : undefined })}
      />
    </div>
  );
}

function CampoDeBusca({ inicial, aoBuscar }: { inicial: string; aoBuscar: (b?: string) => void }) {
  const [texto, setTexto] = useState(inicial);
  useEffect(() => {
    const limpo = texto.trim();
    if (limpo === inicial) return;
    const t = setTimeout(() => aoBuscar(limpo === "" ? undefined : limpo), ATRASO_DA_BUSCA);
    return () => clearTimeout(t);
  }, [texto, inicial, aoBuscar]);
  return (
    <Input
      type="search"
      aria-label="Buscar processo"
      placeholder="Número ou parte contrária"
      maxLength={100}
      className="h-9 w-full sm:w-72"
      value={texto}
      onChange={(e) => setTexto(e.target.value)}
    />
  );
}

function Marcador(p: { rotulo: string; ligado: boolean; aoMudar: (ligado: boolean) => void }) {
  return (
    <label className="flex items-center gap-2">
      <input type="checkbox" checked={p.ligado} onChange={(e) => p.aoMudar(e.target.checked)} />
      {p.rotulo}
    </label>
  );
}
