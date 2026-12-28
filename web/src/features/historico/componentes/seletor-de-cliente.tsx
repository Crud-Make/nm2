import { useEffect, useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { MAXIMO_DE_CLIENTES, useClientes } from "../api/seletores";
import { AvisoDeTravado } from "./aviso-de-travado";

const ESPERA_MS = 300;

interface Props {
  valor: string;
  nome: string | undefined;
  aoEscolher: (id: string, nome: string) => void;
}

function useAdiado(texto: string): string {
  const [adiado, setAdiado] = useState(texto);
  useEffect(() => {
    const espera = setTimeout(() => setAdiado(texto.trim()), ESPERA_MS);
    return () => clearTimeout(espera);
  }, [texto]);
  return adiado;
}

// busca na carteira do escritório da sessão; mostra o nome, guarda o id
export function SeletorDeCliente({ valor, nome, aoEscolher }: Props) {
  const [texto, setTexto] = useState("");
  const busca = useAdiado(texto);
  if (valor !== "")
    return (
      <span className="flex items-center gap-2">
        <span className="font-medium">{nome ?? "Cliente escolhido"}</span>
        <Button variante="fantasma" className="h-8" onClick={() => aoEscolher("", "")}>
          Trocar cliente
        </Button>
      </span>
    );
  return (
    <span className="flex w-full max-w-md flex-col gap-1">
      <Input
        aria-label="Buscar cliente"
        placeholder="Nome, CPF/CNPJ ou telefone"
        className="h-8"
        maxLength={100}
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
      />
      <Resultados busca={busca} aoEscolher={aoEscolher} />
    </span>
  );
}

function Resultados({ busca, aoEscolher }: { busca: string; aoEscolher: Props["aoEscolher"] }) {
  const clientes = useClientes(busca);
  if (clientes.isPending)
    return (
      <span role="status" className="text-muted-foreground">
        Buscando clientes…
      </span>
    );
  if (clientes.isError)
    return (
      <span role="alert" className="flex items-center gap-2 text-destructive">
        {clientes.error.message}
        <Button variante="contorno" className="h-8" onClick={() => void clientes.refetch()}>
          Tentar de novo
        </Button>
      </span>
    );
  const { itens, total } = clientes.data;
  if (itens.length === 0)
    return (
      <span className="text-muted-foreground">Nenhum cliente com esse nome ou documento.</span>
    );
  return <ListaDeClientes itens={itens} total={total} aoEscolher={aoEscolher} />;
}

interface PropsDaLista {
  itens: { id: string; nome: string; processamentoAutorizado?: boolean }[];
  total: number;
  aoEscolher: Props["aoEscolher"];
}

function ListaDeClientes({ itens, total, aoEscolher }: PropsDaLista) {
  return (
    <span className="flex flex-col">
      <ul aria-label="Clientes encontrados" className="max-h-48 divide-y overflow-y-auto border">
        {itens.map((c) => (
          <li key={c.id}>
            <button
              type="button"
              className="w-full px-2 py-1 text-left hover:bg-[#9dd5fa]/20"
              onClick={() => aoEscolher(c.id, c.nome)}
            >
              {c.nome}
              {c.processamentoAutorizado === false && <AvisoDeTravado />}
            </button>
          </li>
        ))}
      </ul>
      {total > MAXIMO_DE_CLIENTES && (
        <span className="text-xs text-muted-foreground">
          Mostrando {MAXIMO_DE_CLIENTES} de {total}. Refine a busca.
        </span>
      )}
    </span>
  );
}
