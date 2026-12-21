import { cn } from "cn";

import { Button } from "@/ui/button";

import type { CampoDoCalculo } from "../../api/planilha";
import { agruparCampos, chaveDaPeca } from "./agrupar";
import { ItemDaLinha, ehLargo, ligacaoDa, type Ligacao } from "./item-da-linha";
import { AjudaDosItens, CabecalhoCompacto, LinhaCompacta, ehCompacta } from "./lista-compacta";
import { PenaEmLinha } from "./pena-do-formulario";
import { novaLinha, visivel, type Erros, type Linha, type Valor } from "./valores";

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
  const compacta = ehCompacta(campo);
  const LinhaDaVez = compacta ? LinhaCompacta : LinhaDaLista;
  const mudarLinha = (i: number, nova: Linha) =>
    aoMudar(linhas.map((l, j) => (j === i ? nova : l)));
  return (
    <div className="min-w-0 space-y-2 sm:col-span-2">
      <TituloDaLista campo={campo} quantas={linhas.length} />
      {linhas.length === 0 && <p className="text-xs text-muted-foreground">Nenhuma linha ainda.</p>}
      {compacta && <AjudaDosItens campo={campo} />}
      {compacta && linhas.length > 0 && <CabecalhoCompacto campo={campo} />}
      {linhas.map((linha, i) => (
        <LinhaDaVez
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
        onClick={() => aoMudar([...linhas, novaLinha(campo, linhas)])}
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

// linha em cartão (condenações, férias): número e "Remover" em cima, os campos com a largura toda
function LinhaDaLista(p: PropsDaLinha) {
  const prefixo = `${p.campo.chave}[${p.indice}]`;
  const itens = (p.campo.itens ?? []).filter((item) => visivel(item, p.linha));
  const lig = ligacaoDa(p);
  return (
    <div className="space-y-2 border-l-2 border-border pl-3">
      <div className="flex items-center justify-between gap-2">
        <span className="text-xs text-muted-foreground tabular-nums">Linha {p.indice + 1}</span>
        <Button
          variante="fantasma"
          className="h-7 px-2 text-xs"
          aria-label={`Remover linha ${p.indice + 1}`}
          onClick={p.aoRemover}
        >
          Remover
        </Button>
      </div>
      <Entradas itens={itens.filter((i) => i.tipo !== "booleano")} lig={lig} />
      <Marcas itens={itens.filter((i) => i.tipo === "booleano")} lig={lig} />
      {p.erros[prefixo] !== undefined && (
        <p className="text-xs text-destructive">{p.erros[prefixo]}</p>
      )}
    </div>
  );
}

// datas, números e opções numa grade; opção e pena em anos, meses e dias ocupam duas colunas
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
          <ItemDaLinha
            key={p.campo.chave}
            item={p.campo}
            lig={lig}
            className={cn(ehLargo(p.campo) && "col-span-full sm:col-span-2")}
          />
        ),
      )}
    </div>
  );
}

// as caixas de marcar (violência, hediondo, gozadas, pagas...) juntas, embaixo das entradas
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
