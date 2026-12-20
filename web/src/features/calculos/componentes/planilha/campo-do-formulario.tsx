import type { ComponentType } from "react";

import { Button } from "@/ui/button";

import type { CampoDoCalculo, TipoDoCampo } from "../../api/planilha";
import {
  CampoBooleano,
  CampoData,
  CampoDecimal,
  CampoInteiro,
  CampoMes,
  CampoMoeda,
  CampoOpcao,
  CampoPercentual,
  CampoTexto,
  type PropsDoCampo,
} from "./campos-do-calculo";
import { linhaVazia, visivel, type Erros, type Linha, type Valor } from "./valores";

const POR_TIPO: Record<Exclude<TipoDoCampo, "lista">, ComponentType<PropsDoCampo>> = {
  texto: CampoTexto,
  inteiro: CampoInteiro,
  decimal: CampoDecimal,
  moeda: CampoMoeda,
  percentual: CampoPercentual,
  data: CampoData,
  mes: CampoMes,
  booleano: CampoBooleano,
  opcao: CampoOpcao,
};

type Props = {
  campo: CampoDoCalculo;
  valor: Valor;
  erros: Erros;
  aoMudar: (v: Valor) => void;
};

export function CampoDoFormulario({ campo, valor, erros, aoMudar }: Props) {
  if (campo.tipo === "lista") {
    return <CampoLista campo={campo} valor={valor} erros={erros} aoMudar={aoMudar} />;
  }
  const Componente = POR_TIPO[campo.tipo];
  return (
    <Componente
      campo={campo}
      id={`calculo-${campo.chave}`}
      valor={Array.isArray(valor) ? "" : valor}
      erro={erros[campo.chave]}
      aoMudar={aoMudar}
    />
  );
}

// lista de lançamentos (ex.: valores já recebidos): adicionar e remover linhas até maxItens
function CampoLista({ campo, valor, erros, aoMudar }: Props) {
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

function LinhaDaLista({ campo, indice, linha, erros, aoMudar, aoRemover }: PropsDaLinha) {
  const prefixo = `${campo.chave}[${indice}]`;
  return (
    <div className="flex flex-wrap items-start gap-3 border-l-2 border-border pl-3">
      {(campo.itens ?? [])
        .filter((item) => visivel(item, linha))
        .map((item) => {
          if (item.tipo === "lista") return null;
          const Componente = POR_TIPO[item.tipo];
          return (
            <div key={item.chave} className="min-w-36 flex-1">
              <Componente
                campo={item}
                id={`calculo-${campo.chave}-${indice}-${item.chave}`}
                rotulo={`${item.rotulo} (linha ${indice + 1})`}
                valor={linha[item.chave] ?? ""}
                erro={erros[`${prefixo}.${item.chave}`]}
                aoMudar={(v) => aoMudar({ ...linha, [item.chave]: v })}
              />
            </div>
          );
        })}
      {erros[prefixo] !== undefined && (
        <p className="w-full text-xs text-destructive">{erros[prefixo]}</p>
      )}
      <Button variante="fantasma" className="mt-5 h-9 px-2 text-xs" onClick={aoRemover}>
        Remover linha {indice + 1}
      </Button>
    </div>
  );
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
