import { Button } from "@/ui/button";

import type { CampoDoCalculo } from "../../api/planilha";
import { agruparCampos, chaveDaPeca } from "./agrupar";
import type { PropsDoCampo } from "./campos-do-calculo";
import { PenaEmLinha } from "./pena-do-formulario";
import { POR_TIPO } from "./por-tipo";
import {
  linhaVazia,
  visivel,
  type Erros,
  type Linha,
  type Valor,
  type ValorSimples,
} from "./valores";

type Props = {
  campo: CampoDoCalculo;
  valor: Valor;
  erros: Erros;
  aoMudar: (v: Valor) => void;
};

// lista de lançamentos (recebidos, parcelas, condenações, detrações): uma linha por lançamento até maxItens
export function CampoLista({ campo, valor, erros, aoMudar }: Props) {
  const linhas = Array.isArray(valor) ? valor : [];
  const cheia = campo.maxItens !== undefined && linhas.length >= campo.maxItens;
  const mudarLinha = (i: number, nova: Linha) =>
    aoMudar(linhas.map((l, j) => (j === i ? nova : l)));
  return (
    <div className="space-y-2 sm:col-span-2">
      <TituloDaLista campo={campo} quantas={linhas.length} />
      {linhas.length === 0 && <p className="text-xs text-muted-foreground">Nenhuma linha ainda.</p>}
      {linhas.map((linha, i) => (
        <LinhaDaLista
          key={i}
          campo={campo}
          indice={i}
          linha={linha}
          erros={erros}
          aoMudar={(nova) => mudarLinha(i, nova)}
          aoRemover={() => aoMudar(linhas.filter((_, j) => j !== i))}
        />
      ))}
      {erros[campo.chave] !== undefined && (
        <p className="text-xs text-destructive">{erros[campo.chave]}</p>
      )}
      <Button
        variante="contorno"
        className="h-8"
        disabled={cheia}
        onClick={() => aoMudar([...linhas, linhaVazia(campo)])}
      >
        {cheia ? "Limite de linhas atingido" : "Adicionar linha"}
      </Button>
    </div>
  );
}

type PropsDaLinha = {
  campo: CampoDoCalculo;
  indice: number;
  linha: Linha;
  erros: Erros;
  aoMudar: (l: Linha) => void;
  aoRemover: () => void;
};

type Ligacao = {
  idDe: (chave: string) => string;
  valorDe: (chave: string) => ValorSimples;
  erroDe: (chave: string) => string | undefined;
  aoMudar: (chave: string, v: ValorSimples) => void;
  linha: number;
};

function LinhaDaLista({ campo, indice, linha, erros, aoMudar, aoRemover }: PropsDaLinha) {
  const prefixo = `${campo.chave}[${indice}]`;
  const itens = (campo.itens ?? []).filter((item) => visivel(item, linha));
  const lig: Ligacao = {
    idDe: (chave) => `calculo-${campo.chave}-${indice}-${chave}`,
    valorDe: (chave) => linha[chave] ?? "",
    erroDe: (chave) => erros[`${prefixo}.${chave}`],
    aoMudar: (chave, v) => aoMudar({ ...linha, [chave]: v }),
    linha: indice + 1,
  };
  return (
    <div className="flex items-start gap-3 border-l-2 border-border pl-3">
      <span aria-hidden className="w-4 pt-7 text-xs text-muted-foreground tabular-nums">
        {indice + 1}
      </span>
      <div className="min-w-0 flex-1 space-y-3">
        <Entradas itens={itens.filter((i) => i.tipo !== "booleano")} lig={lig} />
        <Marcas itens={itens.filter((i) => i.tipo === "booleano")} lig={lig} />
        {erros[prefixo] !== undefined && (
          <p className="text-xs text-destructive">{erros[prefixo]}</p>
        )}
      </div>
      <Button
        variante="fantasma"
        className="mt-5 h-9 px-2 text-xs"
        aria-label={`Remover linha ${indice + 1}`}
        onClick={aoRemover}
      >
        Remover
      </Button>
    </div>
  );
}

// datas, números e opções numa grade; a pena em anos, meses e dias ocupa duas colunas
function Entradas({ itens, lig }: { itens: CampoDoCalculo[]; lig: Ligacao }) {
  if (itens.length === 0) return null;
  return (
    <div className="grid grid-cols-[repeat(auto-fill,minmax(10rem,1fr))] items-end gap-3">
      {agruparCampos(itens).map((p) =>
        p.tipo === "pena" ? (
          <PenaEmLinha
            key={chaveDaPeca(p)}
            campos={p.campos}
            className="col-span-full sm:col-span-2"
            {...lig}
          />
        ) : (
          <ItemDaLinha key={p.campo.chave} item={p.campo} lig={lig} />
        ),
      )}
    </div>
  );
}

// as caixas de marcar (violência, hediondo, homologada...) juntas, embaixo das entradas
function Marcas({ itens, lig }: { itens: CampoDoCalculo[]; lig: Ligacao }) {
  if (itens.length === 0) return null;
  return (
    <div className="flex flex-wrap gap-x-5 gap-y-1.5">
      {itens.map((item) => (
        <ItemDaLinha key={item.chave} item={item} lig={lig} />
      ))}
    </div>
  );
}

function ItemDaLinha({ item, lig }: { item: CampoDoCalculo; lig: Ligacao }) {
  if (item.tipo === "lista") return null;
  const Componente = POR_TIPO[item.tipo];
  const props: PropsDoCampo = {
    campo: item,
    id: lig.idDe(item.chave),
    valor: lig.valorDe(item.chave),
    erro: lig.erroDe(item.chave),
    aoMudar: (v) => lig.aoMudar(item.chave, v),
    linha: lig.linha,
  };
  return <Componente {...props} />;
}

function TituloDaLista({ campo, quantas }: { campo: CampoDoCalculo; quantas: number }) {
  return (
    <>
      <p className="text-xs font-medium">
        {campo.rotulo}
        {campo.maxItens !== undefined && (
          <span className="font-normal text-muted-foreground tabular-nums">
            {" "}
            ({quantas} de {campo.maxItens})
          </span>
        )}
      </p>
      {campo.ajuda !== undefined && (
        <p className="text-[11px] text-muted-foreground">{campo.ajuda}</p>
      )}
    </>
  );
}
