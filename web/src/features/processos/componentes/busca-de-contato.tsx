import { useEffect, useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useContatos } from "../api/processos";

const ATRASO_DA_BUSCA = 300;
const MINIMO_DE_LETRAS = 2;

function useAtrasado(valor: string): string {
  const [atrasado, definir] = useState(valor);
  useEffect(() => {
    const t = setTimeout(() => definir(valor), ATRASO_DA_BUSCA);
    return () => clearTimeout(t);
  }, [valor]);
  return atrasado;
}

interface Props {
  id: string;
  ocupado?: boolean;
  aoEscolher: (contato: { id: string; nome: string }) => void;
}

// busca o cliente pelo nome a partir de 2 letras, como a aba Movimentações
export function BuscaDeContato({ id, ocupado = false, aoEscolher }: Props) {
  const [texto, setTexto] = useState("");
  const atrasado = useAtrasado(texto.trim());
  const busca = atrasado.length >= MINIMO_DE_LETRAS ? atrasado : "";
  const contatos = useContatos(busca);
  const resultados = busca === "" ? undefined : contatos.data?.itens;
  return (
    <div className="space-y-2">
      <Input
        id={id}
        aria-label="Buscar cliente"
        placeholder="Nome do cliente (2 letras ou mais)"
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
      />
      {contatos.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível buscar clientes.
        </p>
      )}
      {resultados?.length === 0 && (
        <p className="text-sm text-muted-foreground">Nenhum cliente com esse nome.</p>
      )}
      <Resultados
        itens={resultados}
        ocupado={ocupado}
        aoEscolher={(c) => {
          aoEscolher(c);
          setTexto("");
        }}
      />
    </div>
  );
}

interface ResultadosProps {
  itens?: { id: string; nome: string }[];
  ocupado: boolean;
  aoEscolher: (contato: { id: string; nome: string }) => void;
}

function Resultados({ itens, ocupado, aoEscolher }: ResultadosProps) {
  return (
    <ul className="space-y-1">
      {itens?.map((c) => (
        <li key={c.id}>
          <Button
            variante="fantasma"
            className="h-8 w-full justify-start"
            disabled={ocupado}
            onClick={() => aoEscolher({ id: c.id, nome: c.nome })}
          >
            {c.nome}
          </Button>
        </li>
      ))}
    </ul>
  );
}
