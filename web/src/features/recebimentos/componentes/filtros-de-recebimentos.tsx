import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useEquipe } from "../api/busca";
import type { FiltroTipo, Filtros } from "../indicadores";
import { SELETOR } from "./campo";

function tipoDe(valor: string): FiltroTipo {
  if (valor === "administrativo" || valor === "rpv" || valor === "precatorio")
    return valor;
  return "todos";
}

const TIPOS: readonly { valor: FiltroTipo; rotulo: string }[] = [
  { valor: "todos", rotulo: "Todos os tipos" },
  { valor: "administrativo", rotulo: "Administrativo" },
  { valor: "rpv", rotulo: "RPV" },
  { valor: "precatorio", rotulo: "Precatório" },
];

interface Props {
  filtros: Filtros;
  aoMudar: (parte: Partial<Filtros>) => void;
}

export function FiltrosDeRecebimentos({ filtros, aoMudar }: Props) {
  return (
    <div className="flex flex-wrap gap-3 print:hidden">
      <Busca valor={filtros.busca} aoMudar={(busca) => aoMudar({ busca })} />
      <SeletorDeTipo
        tipo={filtros.tipo}
        aoMudar={(tipo) => aoMudar({ tipo })}
      />
      <SeletorDeColaborador
        id={filtros.responsavelId}
        aoMudar={(responsavelId) => aoMudar({ responsavelId })}
      />
      <Button
        variante={filtros.somenteAtrasados ? "padrao" : "contorno"}
        aria-pressed={filtros.somenteAtrasados}
        onClick={() => aoMudar({ somenteAtrasados: !filtros.somenteAtrasados })}
      >
        Somente atrasados
      </Button>
    </div>
  );
}

function Busca(p: { valor: string; aoMudar: (valor: string) => void }) {
  return (
    <Input
      aria-label="Buscar por cliente, NB ou processo"
      placeholder="Buscar por cliente, NB ou processo..."
      className="min-w-[220px] flex-1"
      value={p.valor}
      onChange={(evento) => p.aoMudar(evento.target.value)}
    />
  );
}

function SeletorDeTipo(p: {
  tipo: FiltroTipo;
  aoMudar: (tipo: FiltroTipo) => void;
}) {
  return (
    <select
      aria-label="Tipo"
      className={`${SELETOR} w-[190px] shrink-0`}
      value={p.tipo}
      onChange={(evento) => p.aoMudar(tipoDe(evento.target.value))}
    >
      {TIPOS.map((tipo) => (
        <option key={tipo.valor} value={tipo.valor}>
          {tipo.rotulo}
        </option>
      ))}
    </select>
  );
}

function SeletorDeColaborador(p: {
  id: string;
  aoMudar: (id: string) => void;
}) {
  const equipe = useEquipe();
  return (
    <select
      aria-label="Colaborador"
      className={`${SELETOR} w-[190px] shrink-0`}
      value={p.id}
      onChange={(evento) => p.aoMudar(evento.target.value)}
    >
      <option value="todos">Todos os colaboradores</option>
      {(equipe.data ?? []).map((pessoa) => (
        <option key={pessoa.id} value={pessoa.id}>
          {pessoa.nome}
        </option>
      ))}
    </select>
  );
}
