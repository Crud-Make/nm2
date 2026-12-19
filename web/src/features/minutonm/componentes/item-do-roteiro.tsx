import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import type { ItemDoRoteiro } from "../api/roteiro";

export const TIPOS_DO_ITEM: Record<ItemDoRoteiro["tipo"], string> = {
  secao: "Seção",
  tese: "Tese",
  pedido: "Pedido",
  fonte: "Fonte",
};

const CAMPO =
  "w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";

interface Props {
  item: ItemDoRoteiro;
  posicao: number;
  total: number;
  aoMudar: (item: ItemDoRoteiro) => void;
  aoMover: (destino: number) => void;
  aoCortar: () => void;
}

// um item do roteiro: tipo, título e detalhe editáveis; subir/descer para quem usa o teclado
export function ItemDoRoteiroEditavel(p: Props) {
  const n = p.posicao + 1;
  const { item, aoMudar } = p;
  return (
    <div className="grid flex-1 gap-2 md:grid-cols-[8rem_1fr]">
      <select
        aria-label={`Tipo do item ${n}`}
        className="h-10 rounded-lg border border-input bg-card px-2 text-sm"
        value={item.tipo}
        onChange={(e) => aoMudar({ ...item, tipo: tipoDe(e.target.value) })}
      >
        {Object.entries(TIPOS_DO_ITEM).map(([valor, rotulo]) => (
          <option key={valor} value={valor}>
            {rotulo}
          </option>
        ))}
      </select>
      <Input
        aria-label={`Título do item ${n}`}
        maxLength={300}
        value={item.titulo}
        onChange={(e) => aoMudar({ ...item, titulo: e.target.value })}
      />
      <textarea
        aria-label={`Detalhe do item ${n}`}
        maxLength={2000}
        rows={2}
        className={`${CAMPO} md:col-start-2`}
        value={item.detalhe ?? ""}
        onChange={(e) => aoMudar({ ...item, detalhe: e.target.value })}
      />
      <AcoesDoItem {...p} />
    </div>
  );
}

function AcoesDoItem({ posicao, total, aoMover, aoCortar }: Props) {
  const n = posicao + 1;
  const acoes = [
    {
      rotulo: "Subir",
      travado: posicao === 0,
      fazer: () => aoMover(posicao - 1),
    },
    {
      rotulo: "Descer",
      travado: posicao === total - 1,
      fazer: () => aoMover(posicao + 1),
    },
    { rotulo: "Cortar", travado: total === 1, fazer: aoCortar },
  ];
  return (
    <div className="flex flex-wrap gap-1 md:col-start-2">
      {acoes.map((a) => (
        <Button
          key={a.rotulo}
          variante="fantasma"
          className="h-8"
          disabled={a.travado}
          aria-label={`${a.rotulo} item ${n}`}
          onClick={a.fazer}
        >
          {a.rotulo}
        </Button>
      ))}
    </div>
  );
}

function tipoDe(valor: string): ItemDoRoteiro["tipo"] {
  return valor === "tese" || valor === "pedido" || valor === "fonte"
    ? valor
    : "secao";
}
