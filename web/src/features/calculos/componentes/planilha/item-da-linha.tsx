import type { CampoDoCalculo } from "../../api/planilha";
import type { PropsDoCampo } from "./campos-do-calculo";
import { POR_TIPO } from "./por-tipo";
import type { Erros, Linha, ValorSimples } from "./valores";

// o que cada campo de uma linha de lista precisa para ler, mudar e mostrar o erro do servidor
export type Ligacao = {
  idDe: (chave: string) => string;
  valorDe: (chave: string) => ValorSimples;
  erroDe: (chave: string) => string | undefined;
  aoMudar: (chave: string, v: ValorSimples) => void;
  linha: number;
};

type Origem = {
  campo: CampoDoCalculo;
  indice: number;
  linha: Linha;
  erros: Erros;
  aoMudar: (l: Linha) => void;
};

export function ligacaoDa({ campo, indice, linha, erros, aoMudar }: Origem): Ligacao {
  const prefixo = `${campo.chave}[${indice}]`;
  return {
    idDe: (chave) => `calculo-${campo.chave}-${indice}-${chave}`,
    valorDe: (chave) => linha[chave] ?? "",
    erroDe: (chave) => erros[`${prefixo}.${chave}`],
    aoMudar: (chave, v) => aoMudar({ ...linha, [chave]: v }),
    linha: indice + 1,
  };
}

type Props = { item: CampoDoCalculo; lig: Ligacao; compacto?: boolean; className?: string };

export function ItemDaLinha({ item, lig, compacto = false, className }: Props) {
  if (item.tipo === "lista") return null;
  const Componente = POR_TIPO[item.tipo];
  const props: PropsDoCampo = {
    campo: item,
    id: lig.idDe(item.chave),
    valor: lig.valorDe(item.chave),
    erro: lig.erroDe(item.chave),
    aoMudar: (v) => lig.aoMudar(item.chave, v),
    linha: lig.linha,
    compacto,
  };
  return (
    <div className={className}>
      <Componente {...props} />
    </div>
  );
}

// opção e texto livre precisam de mais largura que data, mês ou número
export function ehLargo(item: CampoDoCalculo): boolean {
  return item.tipo === "opcao" || item.tipo === "texto";
}
