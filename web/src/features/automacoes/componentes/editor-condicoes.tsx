import { Fragment } from "react";

import { Button } from "@/ui/button";

import type { Condicao } from "../api/automacoes";
import { camposDoGatilho, type Catalogo } from "../api/catalogo";
import { useEtiquetas } from "../api/opcoes";
import {
  contarCondicoes,
  LIMITES,
  novaCondicao,
  type ItemDoRascunho,
  type Rascunho,
} from "../regra";
import { ErroDoCampo } from "./campo";
import { LinhaDaCondicao } from "./linha-da-condicao";

interface Props {
  catalogo: Catalogo;
  rascunho: Pick<Rascunho, "alvo" | "gatilho" | "escopo" | "itens">;
  erros: Record<number, string>;
  erroGeral?: string;
  aoMudar: (itens: ItemDoRascunho[]) => void;
}

// os itens valem juntos (E); dentro de um grupo, basta uma (OU). O número é o do item, como no 422 do servidor
export function EditorDeCondicoes({ catalogo, rascunho: r, erros, erroGeral, aoMudar }: Props) {
  const campos = camposDoGatilho(catalogo, r.gatilho);
  const primeiro = campos[0];
  const nova = primeiro && novaCondicao(primeiro.campo, primeiro.operadores[0] ?? "e");
  const cabe = nova !== undefined && contarCondicoes(r.itens) < LIMITES[r.alvo].condicoes;
  const trocar = (i: number, item: ItemDoRascunho | undefined) =>
    aoMudar(r.itens.flatMap((x, j) => (j !== i ? [x] : item === undefined ? [] : [item])));
  return (
    <fieldset className="space-y-3">
      <legend className="text-sm font-medium">Só se (todas valem)</legend>
      {r.itens.length === 0 && (
        <p className="text-sm text-muted-foreground">Sem condição: vale para todo evento.</p>
      )}
      <EtiquetasConhecidas />
      {r.itens.map((item, i) => (
        <Item
          key={i}
          n={i + 1}
          {...{ catalogo, campos, item, escopo: r.escopo }}
          nova={cabe ? nova : undefined}
          erro={erros[i]}
          aoMudar={(novo) => trocar(i, novo)}
        />
      ))}
      <ErroDoCampo id="regra-condicoes-erro">{erroGeral}</ErroDoCampo>
      {cabe && (
        <Button
          variante="contorno"
          onClick={() => aoMudar([...r.itens, { grupo: false, condicoes: [nova] }])}
        >
          Incluir condição
        </Button>
      )}
    </fieldset>
  );
}

// sugestões do valor da condição de etiquetas
function EtiquetasConhecidas() {
  const etiquetas = useEtiquetas();
  return (
    <datalist id="regra-etiquetas">
      {(etiquetas.data ?? []).map((e) => (
        <option key={e} value={e} />
      ))}
    </datalist>
  );
}

interface PropsDoItem extends Pick<Props, "catalogo"> {
  n: number;
  campos: ReturnType<typeof camposDoGatilho>;
  item: ItemDoRascunho;
  escopo: Rascunho["escopo"];
  nova: Condicao | undefined;
  erro?: string;
  // undefined tira o item
  aoMudar: (item: ItemDoRascunho | undefined) => void;
}

function Item({ n, item, nova, erro, aoMudar, ...resto }: PropsDoItem) {
  const idDoErro = `regra-condicao-${n}-erro`;
  const mudar = (condicoes: Condicao[]) =>
    aoMudar(condicoes.length === 0 ? undefined : { ...item, condicoes });
  return (
    <div className="space-y-1">
      {item.condicoes.map((c, j) => (
        <Fragment key={j}>
          {j > 0 && <p className="text-xs font-medium text-muted-foreground uppercase">ou</p>}
          <LinhaDaCondicao
            {...resto}
            sufixo={j === 0 ? `${n}` : `${n}, ou ${j + 1}`}
            idDoErro={idDoErro}
            condicao={c}
            erro={erro}
            aoMudar={(trocada) => mudar(item.condicoes.map((x, k) => (k === j ? trocada : x)))}
            aoTirar={() => mudar(item.condicoes.filter((_, k) => k !== j))}
          />
        </Fragment>
      ))}
      {nova !== undefined && (
        <Button
          variante="fantasma"
          className="h-8 px-2"
          aria-label={`Incluir "ou" na condição ${n}`}
          onClick={() => aoMudar({ grupo: true, condicoes: [...item.condicoes, nova] })}
        >
          Ou outra
        </Button>
      )}
      <ErroDoCampo id={idDoErro}>{erro}</ErroDoCampo>
    </div>
  );
}
