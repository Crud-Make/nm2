import { useDeferredValue, useState } from "react";

import { Input } from "@/ui/input";

import { useClientes, useProcessos } from "../api/tarefas";
import { Campo } from "./campo";

export interface Escolha {
  id: string;
  nome: string;
}

function Escolhido(p: { nome: string; trocar: string; aoTrocar: () => void }) {
  return (
    <div className="flex h-10 items-center justify-between rounded-lg border border-input bg-card px-3 text-sm">
      <span className="truncate">{p.nome}</span>
      <button
        type="button"
        className="text-xs text-muted-foreground underline"
        onClick={p.aoTrocar}
      >
        {p.trocar}
      </button>
    </div>
  );
}

function Lista(p: {
  rotulo: string;
  itens: { id: string; nome: string }[];
  aoEscolher: (item: Escolha) => void;
}) {
  return (
    <ul aria-label={p.rotulo} className="max-h-36 overflow-y-auto rounded-lg border">
      {p.itens.map((item) => (
        <li key={item.id}>
          <button
            type="button"
            className="w-full px-3 py-1.5 text-left text-sm hover:bg-pairar"
            onClick={() => p.aoEscolher(item)}
          >
            {item.nome}
          </button>
        </li>
      ))}
    </ul>
  );
}

function Aviso({ texto, erro = false }: { texto: string; erro?: boolean }) {
  return (
    <p className={erro ? "text-xs text-destructive" : "text-xs text-muted-foreground"}>{texto}</p>
  );
}

export function BuscaDeCliente(p: { escolhido?: Escolha; aoEscolher: (item?: Escolha) => void }) {
  const [texto, setTexto] = useState("");
  const busca = useDeferredValue(texto.trim());
  const clientes = useClientes(busca);
  if (p.escolhido !== undefined) {
    return (
      <Escolhido nome={p.escolhido.nome} trocar="Trocar cliente" aoTrocar={() => p.aoEscolher()} />
    );
  }
  return (
    <div className="space-y-1">
      <Input
        id="cliente"
        name="cliente"
        autoComplete="off"
        placeholder="Buscar cliente pelo nome..."
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
      />
      {busca !== "" && clientes.isPending && <Aviso texto="Buscando..." />}
      {busca !== "" && clientes.isError && (
        <Aviso erro texto="Não foi possível buscar os clientes. Tente de novo." />
      )}
      {busca !== "" && clientes.data?.length === 0 && (
        <Aviso texto="Nenhum cliente com esse nome." />
      )}
      {busca !== "" && clientes.data !== undefined && clientes.data.length > 0 && (
        <Lista
          rotulo="Clientes"
          itens={clientes.data.map((c) => ({ id: c.id, nome: c.nome }))}
          aoEscolher={p.aoEscolher}
        />
      )}
    </div>
  );
}

function nomeDoProcesso(numero: string, parte?: string): string {
  return parte !== undefined && parte !== "" ? `${numero} · ${parte}` : numero;
}

export function BuscaDeProcesso(p: { escolhido?: Escolha; aoEscolher: (item?: Escolha) => void }) {
  const [texto, setTexto] = useState("");
  const busca = useDeferredValue(texto.trim());
  const processos = useProcessos(busca);
  if (p.escolhido !== undefined) {
    return (
      <Escolhido nome={p.escolhido.nome} trocar="Trocar processo" aoTrocar={() => p.aoEscolher()} />
    );
  }
  const itens = (processos.data ?? []).map((item) => ({
    id: item.id,
    nome: nomeDoProcesso(item.numeroCnj, item.parteContraria),
  }));
  return (
    <div className="space-y-1">
      <Input
        id="processo"
        name="processo"
        autoComplete="off"
        placeholder="Número ou parte contrária..."
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
      />
      {busca !== "" && processos.isPending && <Aviso texto="Buscando..." />}
      {busca !== "" && processos.isError && (
        <Aviso erro texto="Não foi possível buscar os processos. Tente de novo." />
      )}
      {busca !== "" && processos.data?.length === 0 && (
        <Aviso texto="Nenhum processo com esse número." />
      )}
      {busca !== "" && itens.length > 0 && (
        <Lista rotulo="Processos" itens={itens} aoEscolher={p.aoEscolher} />
      )}
    </div>
  );
}

export function Vinculos(p: {
  cliente?: Escolha;
  processo?: Escolha;
  aoCliente: (item?: Escolha) => void;
  aoProcesso: (item?: Escolha) => void;
  erroCliente?: string;
  erroProcesso?: string;
}) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <Campo id="cliente" rotulo="Cliente (opcional)" erro={p.erroCliente}>
        <BuscaDeCliente escolhido={p.cliente} aoEscolher={p.aoCliente} />
      </Campo>
      <Campo id="processo" rotulo="Processo (opcional)" erro={p.erroProcesso}>
        <BuscaDeProcesso escolhido={p.processo} aoEscolher={p.aoProcesso} />
      </Campo>
    </div>
  );
}
