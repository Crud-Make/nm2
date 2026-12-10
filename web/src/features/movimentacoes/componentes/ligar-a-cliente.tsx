import { useEffect, useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useContatos, useLigar } from "../api/movimentacoes";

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
  processoId: string;
  cliente?: { id: string; nome: string };
}

export function LigarACliente({ processoId, cliente }: Props) {
  const [aberto, definirAberto] = useState(false);
  const [texto, definirTexto] = useState("");
  const busca = useAtrasado(texto.trim());
  const contatos = useContatos(busca.length >= MINIMO_DE_LETRAS ? busca : "");
  const ligar = useLigar(processoId);
  const resultados =
    busca.length >= MINIMO_DE_LETRAS ? contatos.data?.itens : undefined;

  return (
    <section
      aria-label="Cliente do processo"
      className="space-y-2 rounded-lg border p-3"
    >
      <div className="flex items-center justify-between gap-2 text-sm">
        <span>
          Cliente: <strong>{cliente?.nome ?? "sem cliente"}</strong>
        </span>
        {!aberto && (
          <Button
            variante="contorno"
            className="h-8"
            onClick={() => definirAberto(true)}
          >
            {cliente === undefined ? "Ligar a um cliente" : "Trocar cliente"}
          </Button>
        )}
      </div>
      {aberto && (
        <Busca
          texto={texto}
          aoDigitar={definirTexto}
          contatos={contatos}
          resultados={resultados}
          ligar={ligar}
          aoLigar={(id) =>
            ligar.mutate(id, {
              onSuccess: () => {
                definirAberto(false);
                definirTexto("");
              },
            })
          }
        />
      )}
    </section>
  );
}

interface BuscaProps {
  texto: string;
  aoDigitar: (texto: string) => void;
  contatos: ReturnType<typeof useContatos>;
  resultados:
    NonNullable<ReturnType<typeof useContatos>["data"]>["itens"] | undefined;
  ligar: ReturnType<typeof useLigar>;
  aoLigar: (contatoId: string) => void;
}

function Busca({
  texto,
  aoDigitar,
  contatos,
  resultados,
  ligar,
  aoLigar,
}: BuscaProps) {
  return (
    <div className="space-y-2">
      <Input
        aria-label="Buscar cliente"
        placeholder="Nome do cliente (2 letras ou mais)"
        value={texto}
        onChange={(e) => aoDigitar(e.target.value)}
      />
      {contatos.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível buscar clientes.
        </p>
      )}
      {ligar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível ligar o cliente. Tente de novo.
        </p>
      )}
      {resultados?.length === 0 && (
        <p className="text-sm text-muted-foreground">
          Nenhum cliente com esse nome.
        </p>
      )}
      <ul className="space-y-1">
        {resultados?.map((c) => (
          <li key={c.id}>
            <Button
              variante="fantasma"
              className="h-8 w-full justify-start"
              disabled={ligar.isPending}
              onClick={() => aoLigar(c.id)}
            >
              {c.nome}
            </Button>
          </li>
        ))}
      </ul>
    </div>
  );
}
