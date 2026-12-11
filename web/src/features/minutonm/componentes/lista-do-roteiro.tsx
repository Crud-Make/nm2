import { useState } from "react";

import { Button } from "@/ui/button";

import type { ItemDoRoteiro } from "../api/roteiro";
import { ItemDoRoteiroEditavel } from "./item-do-roteiro";

const MAXIMO = 60;

function mover<T>(lista: T[], de: number, para: number): T[] {
  const nova = [...lista];
  const [item] = nova.splice(de, 1);
  if (item !== undefined) nova.splice(para, 0, item);
  return nova;
}

interface Props {
  itens: ItemDoRoteiro[];
  aoMudar: (itens: ItemDoRoteiro[]) => void;
}

// reordenar: arrastar (HTML5 nativo) ou os botões subir/descer de cada item
export function ListaDoRoteiro({ itens, aoMudar }: Props) {
  const [arrastando, setArrastando] = useState<number | null>(null);
  const novo = (): ItemDoRoteiro => ({
    id: crypto.randomUUID(),
    tipo: "secao",
    titulo: "",
  });
  const soltar = (i: number) => {
    if (arrastando !== null && arrastando !== i)
      aoMudar(mover(itens, arrastando, i));
    setArrastando(null);
  };
  return (
    <>
      <ol
        aria-label="Itens do roteiro"
        className="divide-y divide-border border-y border-border"
      >
        {itens.map((item, i) => (
          <li
            key={item.id}
            draggable
            onDragStart={() => setArrastando(i)}
            onDragOver={(ev) => ev.preventDefault()}
            onDrop={() => soltar(i)}
            className="flex gap-2 py-3"
          >
            <LinhaDoItem itens={itens} aoMudar={aoMudar} posicao={i} />
          </li>
        ))}
      </ol>
      {itens.length < MAXIMO && (
        <Button variante="contorno" onClick={() => aoMudar([...itens, novo()])}>
          Acrescentar item
        </Button>
      )}
    </>
  );
}

function LinhaDoItem({
  itens,
  aoMudar,
  posicao: i,
}: Props & { posicao: number }) {
  const item = itens[i];
  if (item === undefined) return null;
  return (
    <>
      <span
        aria-hidden
        className="cursor-grab pt-2 text-sm text-muted-foreground tabular-nums"
      >
        {i + 1}.
      </span>
      <ItemDoRoteiroEditavel
        item={item}
        posicao={i}
        total={itens.length}
        aoMudar={(mudado) =>
          aoMudar(itens.map((x, j) => (j === i ? mudado : x)))
        }
        aoMover={(destino) => aoMudar(mover(itens, i, destino))}
        aoCortar={() => aoMudar(itens.filter((_, j) => j !== i))}
      />
    </>
  );
}
