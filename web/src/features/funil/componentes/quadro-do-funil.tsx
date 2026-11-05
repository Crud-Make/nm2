import { useRef, useState } from "react";

import type { CartaoFunil, ColunaFunil } from "../api/funil";
import { ColunaDoFunil } from "./coluna-do-funil";

interface Props {
  colunas: ColunaFunil[];
  aoMover: (cartao: CartaoFunil, etapaId: string, rotulo: string) => void;
  aoVerConversa: (conversaId: string) => void;
  aoAbrir: (cartao: CartaoFunil) => void;
  aoNaoLead: (cartao: CartaoFunil) => void;
}

export function QuadroDoFunil(props: Props) {
  const arraste = useArraste();
  if (props.colunas.length === 0) {
    return (
      <p className="py-8 text-center text-sm text-muted-foreground">
        Nenhuma etapa ligada no funil.
      </p>
    );
  }
  return <Grade {...props} arraste={arraste} />;
}

function useArraste() {
  const emArraste = useRef<string | null>(null);
  const [arrastandoId, setArrastandoId] = useState<string | null>(null);
  const [alvoId, setAlvoId] = useState<string | null>(null);
  const marcar = (id: string | null) => {
    emArraste.current = id;
    setArrastandoId(id);
    if (id === null) setAlvoId(null);
  };
  // o dragend pode chegar antes do drop; o microtask deixa o drop ler o id
  const encerrar = () => queueMicrotask(() => marcar(null));
  return { emArraste, arrastandoId, alvoId, setAlvoId, marcar, encerrar };
}

function Grade({
  colunas,
  aoMover,
  aoVerConversa,
  aoAbrir,
  aoNaoLead,
  arraste,
}: Props & { arraste: Arraste }) {
  const soltar = (etapaId: string) => {
    const id = arraste.emArraste.current;
    arraste.marcar(null);
    const destino = destinoDoArraste(colunas, id, etapaId);
    if (destino) aoMover(destino.cartao, destino.para, destino.rotulo);
  };
  return (
    <div
      className="grid min-w-0 gap-2"
      style={{ gridTemplateColumns: `repeat(${colunas.length}, minmax(0, 1fr))` }}
    >
      {colunas.map((coluna, indice) => (
        <ColunaDoFunil
          key={coluna.etapa.id}
          coluna={coluna}
          indice={indice}
          outras={outrasEtapas(colunas, coluna.etapa.id)}
          arrastandoId={arraste.arrastandoId}
          alvo={arraste.alvoId === coluna.etapa.id}
          aoArrastar={arraste.marcar}
          aoSoltarArraste={arraste.encerrar}
          aoSobre={arraste.setAlvoId}
          aoSoltar={() => soltar(coluna.etapa.id)}
          aoMover={aoMover}
          aoVerConversa={aoVerConversa}
          aoAbrir={aoAbrir}
          aoNaoLead={aoNaoLead}
        />
      ))}
    </div>
  );
}

type Arraste = ReturnType<typeof useArraste>;

function outrasEtapas(colunas: ColunaFunil[], atual: string) {
  return colunas
    .filter((coluna) => coluna.etapa.id !== atual)
    .map((coluna) => ({ id: coluna.etapa.id, rotulo: coluna.etapa.rotulo }));
}

function destinoDoArraste(colunas: ColunaFunil[], contatoId: string | null, etapaId: string) {
  const cartao = contatoId === null ? undefined : acharCartao(colunas, contatoId);
  const destino = colunas.find((coluna) => coluna.etapa.id === etapaId);
  if (!cartao || !destino || cartao.etapaId === destino.etapa.id) return undefined;
  return { cartao, para: destino.etapa.id, rotulo: destino.etapa.rotulo };
}

function acharCartao(colunas: ColunaFunil[], contatoId: string) {
  for (const coluna of colunas) {
    const cartao = coluna.cartoes.find((item) => item.contatoId === contatoId);
    if (cartao) return cartao;
  }
  return undefined;
}
