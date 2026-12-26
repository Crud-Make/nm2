import { useEffect, useRef } from "react";

import type { ErroDaPlanilha } from "../../api/erro-da-planilha";
import type { GrupoDoCalculo, TipoDeCalculo } from "../../api/planilha";
import { BlocoRecolhivel } from "./bloco-recolhivel";
import { chaveDoItem, itensDoGrupo } from "./blocos";
import { ItemDoFormulario } from "./campo-do-formulario";
import { iconeDoGrupo } from "./icones-dos-parametros";
import { idDaSecao, idDoCampo, irPara, secoesDo } from "./secoes";
import type { Erros, Valor, Valores } from "./valores";

type Props = {
  tipo: TipoDeCalculo;
  grupos: GrupoDoCalculo[];
  valores: Valores;
  erros: Erros;
  aoMudar: (chave: string, v: Valor) => void;
  fechados: ReadonlySet<string>;
  aoAlternar: (grupo: string) => void;
};

/*
 * Os grupos do catálogo que ficam na coluna "Parâmetros do cálculo" (design.md §6), cada um num
 * bloco recolhível com os campos em duas colunas; o pedido marcado abre o bloco dele logo abaixo.
 */
export function FormularioDoCalculo({ tipo, grupos, valores, erros, ...resto }: Props) {
  const secoes = secoesDo({ ...tipo, grupos }, valores, erros);
  return (
    <div className="space-y-3">
      {grupos.map((g) => {
        const s = secoes.find((x) => x.chave === g.chave);
        return (
          <BlocoRecolhivel
            key={g.chave}
            id={idDaSecao(g.chave)}
            titulo={g.titulo}
            icone={iconeDoGrupo(g.chave)}
            aberto={!resto.fechados.has(g.chave)}
            aoAlternar={() => resto.aoAlternar(g.chave)}
            vazios={s?.vazios.length ?? 0}
            comErro={s?.comErro.length ?? 0}
          >
            <CamposDoGrupo grupo={g} valores={valores} erros={erros} aoMudar={resto.aoMudar} />
          </BlocoRecolhivel>
        );
      })}
    </div>
  );
}

type PropsDoGrupo = Pick<Props, "valores" | "erros" | "aoMudar"> & { grupo: GrupoDoCalculo };

// duas colunas iguais; num grupo de pedidos, cada marca vira uma caixa na linha inteira
function CamposDoGrupo({ grupo, valores, erros, aoMudar }: PropsDoGrupo) {
  const itens = itensDoGrupo(grupo.campos, valores);
  const caixa = itens.some((i) => i.tipo === "bloco");
  return (
    <div className="grid grid-cols-1 items-start gap-x-4 gap-y-3.5 sm:grid-cols-2">
      {itens.map((item) => (
        <ItemDoFormulario
          key={chaveDoItem(item)}
          item={item}
          caixa={caixa}
          valores={valores}
          erros={erros}
          aoMudar={aoMudar}
        />
      ))}
    </div>
  );
}

const raiz = (chave: string) => chave.split(/[[.]/)[0] ?? chave;

// o grupo da coluna dono da chave do erro ("recebidos[1].valor" é do grupo de "recebidos")
export function grupoDoErro(grupos: GrupoDoCalculo[], chave: string): string | undefined {
  return grupos.find((g) => g.campos.some((c) => c.chave === raiz(chave)))?.chave;
}

type Foco = {
  grupos: GrupoDoCalculo[];
  erros: Erros;
  tentativa: number;
  erroDoServidor: ErroDaPlanilha | null;
  abrir: (grupo: string) => void;
};

// a cada "Calcular" com erro (local ou 422), o bloco do campo abre e o foco vai ao campo
export function useFocoNoErro({ grupos, erros, tentativa, erroDoServidor, abrir }: Foco) {
  const atual = useRef({ grupos, erros, abrir });
  useEffect(() => {
    atual.current = { grupos, erros, abrir };
  });
  useEffect(() => {
    if (tentativa === 0 && erroDoServidor === null) return;
    const { grupos: gs, erros: es, abrir: abra } = atual.current;
    const doServidor = erroDoServidor?.campo;
    const candidatas = doServidor === undefined ? Object.keys(es) : [doServidor];
    const chave = candidatas.find((k) => grupoDoErro(gs, k) !== undefined);
    if (chave === undefined) return;
    const grupo = grupoDoErro(gs, chave);
    if (grupo !== undefined) abra(grupo);
    // depois de o bloco abrir e o campo estar na tela
    const t = setTimeout(() => irPara(idDoCampo(chave), grupo), 0);
    return () => clearTimeout(t);
  }, [tentativa, erroDoServidor]);
}
