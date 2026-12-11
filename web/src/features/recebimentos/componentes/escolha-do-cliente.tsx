import { useDeferredValue, useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useClientes } from "../api/busca";
import type { ClienteEscolhido } from "../formulario";
import { Campo } from "./campo";

export function EscolhaDoCliente(p: {
  cliente: ClienteEscolhido | null;
  aoEscolher: (cliente: ClienteEscolhido | null) => void;
}) {
  const [texto, setTexto] = useState("");
  if (p.cliente !== null) {
    return (
      <div className="flex items-center justify-between gap-2 text-sm">
        <span>
          Cliente: <strong>{p.cliente.nome}</strong>
        </span>
        <Button variante="fantasma" onClick={() => p.aoEscolher(null)}>
          Trocar cliente
        </Button>
      </div>
    );
  }
  return (
    <Campo id="rec-cliente" rotulo="Cliente">
      <Input
        id="rec-cliente"
        type="search"
        autoComplete="off"
        placeholder="Nome do cliente"
        value={texto}
        onChange={(evento) => setTexto(evento.target.value)}
      />
      <Resultados texto={texto} aoEscolher={p.aoEscolher} />
    </Campo>
  );
}

function Resultados(p: {
  texto: string;
  aoEscolher: (cliente: ClienteEscolhido) => void;
}) {
  const busca = useDeferredValue(p.texto.trim());
  const clientes = useClientes(busca);
  if (busca.length < 2) {
    return (
      <p className="text-xs text-muted-foreground">
        Digite ao menos 2 letras do nome.
      </p>
    );
  }
  if (clientes.isPending)
    return <p className="text-xs text-muted-foreground">Buscando...</p>;
  if (clientes.isError) {
    return (
      <p className="text-xs text-destructive">
        Não foi possível buscar clientes.
      </p>
    );
  }
  if (clientes.data.length === 0) {
    return (
      <p className="text-xs text-muted-foreground">
        Nenhum cliente com esse nome.
      </p>
    );
  }
  return (
    <ul className="flex flex-col">
      {clientes.data.map((cliente) => (
        <li key={cliente.id}>
          <Button variante="fantasma" onClick={() => p.aoEscolher(cliente)}>
            {cliente.nome}
          </Button>
        </li>
      ))}
    </ul>
  );
}
