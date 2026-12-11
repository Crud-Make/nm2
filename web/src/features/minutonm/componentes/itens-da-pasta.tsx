import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useApagarItem,
  useItensDaPasta,
  type ItemBiblioteca,
} from "../api/biblioteca";
import { ESTADOS_DO_DOCUMENTO } from "../formatacao";
import {
  ehArquivo,
  mensagemDaBiblioteca,
  NOMES_DO_TIPO,
} from "../formatacao-da-biblioteca";
import { Compartilhar } from "./compartilhar";

export function ItensDaPasta({ pastaId }: { pastaId: string }) {
  const consulta = useItensDaPasta(pastaId);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo os itens da pasta">
        <Esqueleto className="h-12 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler os itens da pasta."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) {
    return (
      <EstadoVazio titulo="Pasta vazia">
        Envie um documento ou uma peça pronta, ou ponha um modelo, prompt ou
        artigo.
      </EstadoVazio>
    );
  }
  return (
    <ul className="divide-y border-y">
      {consulta.data.map((item) => (
        <LinhaDoItem key={item.id} item={item} />
      ))}
    </ul>
  );
}

function LinhaDoItem({ item }: { item: ItemBiblioteca }) {
  const [compartilhando, setCompartilhando] = useState(false);
  return (
    <li className="flex flex-wrap items-baseline gap-x-6 gap-y-1 py-2">
      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-medium">{item.nome}</p>
        <p className="text-sm text-muted-foreground">
          {NOMES_DO_TIPO[item.tipo]}
        </p>
      </div>
      <EstadoDoArquivo item={item} />
      <AcoesDoItem
        item={item}
        compartilhando={compartilhando}
        aoCompartilhar={() => setCompartilhando(!compartilhando)}
      />
      {compartilhando && (
        <div className="w-full">
          <Compartilhar
            alvo="item"
            id={item.id}
            nome={item.nome}
            aoTerminar={() => setCompartilhando(false)}
          />
        </div>
      )}
    </li>
  );
}

interface PropsDasAcoes {
  item: ItemBiblioteca;
  compartilhando: boolean;
  aoCompartilhar: () => void;
}

// compartilhar, só o dono; tirar, quem pode editar
function AcoesDoItem({ item, compartilhando, aoCompartilhar }: PropsDasAcoes) {
  const tirar = useApagarItem();
  return (
    <>
      <div className="flex gap-2">
        {item.permissao === "dono" && (
          <Button
            variante="contorno"
            className="h-8"
            aria-expanded={compartilhando}
            aria-label={`Compartilhar ${item.nome}`}
            onClick={aoCompartilhar}
          >
            Compartilhar
          </Button>
        )}
        {item.permissao !== "ver" && (
          <Button
            variante="fantasma"
            className="h-8"
            disabled={tirar.isPending}
            aria-label={`Tirar ${item.nome} da Biblioteca`}
            onClick={() => tirar.mutate(item.id)}
          >
            Tirar da Biblioteca
          </Button>
        )}
      </div>
      {tirar.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          {mensagemDaBiblioteca(tirar.error, "tirar o item")}
        </p>
      )}
    </>
  );
}

// documento e peça mostram se o texto já foi lido
function EstadoDoArquivo({ item }: { item: ItemBiblioteca }) {
  if (!ehArquivo(item) || item.estado === undefined) return null;
  const problema =
    item.estado === "ilegivel" || item.estado === "grande_demais";
  return (
    <p
      className={cn(
        "text-sm",
        problema && "font-medium text-destructive",
        item.estado === "extraindo" && "text-muted-foreground",
      )}
    >
      {ESTADOS_DO_DOCUMENTO[item.estado]}
    </p>
  );
}
