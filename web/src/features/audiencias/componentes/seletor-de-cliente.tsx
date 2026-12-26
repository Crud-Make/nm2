import { useDeferredValue, useState } from "react";

import { Input } from "@/ui/input";

import { useClientes } from "../api/audiencias";

interface Escolhido {
  id: string;
  nome: string;
}

function Resultados({ busca, aoEscolher }: { busca: string; aoEscolher: (c: Escolhido) => void }) {
  const clientes = useClientes(busca);
  if (clientes.isError) {
    return (
      <p className="text-xs text-destructive">
        Não foi possível buscar os clientes. Tente de novo.
      </p>
    );
  }
  if (clientes.data?.length === 0) {
    return <p className="text-xs text-muted-foreground">Nenhum cliente com esse nome.</p>;
  }
  return (
    <ul aria-label="Clientes" className="max-h-36 overflow-y-auto rounded-lg border">
      {(clientes.data ?? []).map((c) => (
        <li key={c.id}>
          <button
            type="button"
            className="w-full px-3 py-1.5 text-left text-sm hover:bg-pairar"
            onClick={() => aoEscolher({ id: c.id, nome: c.nome })}
          >
            {c.nome}
          </button>
        </li>
      ))}
    </ul>
  );
}

// seletor simples por /v1/clientes; o ClienteCombobox da Controladoria ainda não está na main
export function SeletorDeCliente(p: {
  escolhido?: Escolhido;
  aoEscolher: (cliente?: Escolhido) => void;
  erro?: string;
}) {
  const [texto, setTexto] = useState("");
  const busca = useDeferredValue(texto.trim());
  if (p.escolhido !== undefined) {
    return (
      <div className="flex h-8 items-center justify-between rounded-md border border-input bg-card px-2.5 text-sm">
        <span className="truncate">{p.escolhido.nome}</span>
        <button
          type="button"
          className="text-xs text-muted-foreground underline"
          onClick={() => p.aoEscolher(undefined)}
        >
          Trocar cliente
        </button>
      </div>
    );
  }
  return (
    <div className="space-y-1">
      <Input
        id="cliente"
        name="cliente"
        autoComplete="off"
        placeholder="Buscar cliente pelo nome..."
        aria-invalid={p.erro !== undefined}
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
      />
      <Resultados busca={busca} aoEscolher={p.aoEscolher} />
    </div>
  );
}
