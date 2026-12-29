import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { AvisoDeFalha, Esqueleto } from "@/ui/estado";

import {
  tipoCalculavel,
  useCalculo,
  type AreaDoCalculo,
  type CatalogoDeCalculos,
  type TipoDeCalculo,
} from "../../api/planilha";
import { AREAS } from "./areas";
import { BarraDeAreas } from "./barra-de-areas";
import { CabecalhoDeCalculos } from "./cabecalho-de-calculos";
import { ColunaContexto } from "./coluna-contexto";
import { ColunaParametros } from "./coluna-parametros";
import { ColunaResumo } from "./coluna-resumo";
import { separarGrupos } from "./colunas";
import { HistoricoLateral } from "./historico-lateral";
import { usePlanilha, type Planilha } from "./use-planilha";
import { CARTAO_DA_COLUNA } from "./visual";

/*
 * Cálculos em três colunas (design.md §6): cabeçalho, barra de áreas e, na altura da janela,
 * contexto do caso, parâmetros e resumo com a prévia do PDF. Cada coluna rola por dentro; no
 * celular as colunas se empilham. A conta é do servidor; aqui só se monta e se mostra.
 */
type Props = {
  tipoInicial?: string | null;
  abertoInicial?: string | null;
  aoAbrirPrazos?: () => void;
};

export function PlanilhaDeCalculo({ tipoInicial = null, abertoInicial = null, ...resto }: Props) {
  const p = usePlanilha(tipoInicial, abertoInicial);
  const [historico, setHistorico] = useState(false);
  return (
    <div className="calculos flex min-w-0 flex-col gap-4 p-4 md:px-6 md:py-4 lg:h-full lg:min-h-0">
      <CabecalhoDeCalculos
        aoAbrirHistorico={() => setHistorico(true)}
        aoNovo={p.novo}
        aoAbrirPrazos={() => resto.aoAbrirPrazos?.()}
      />
      <Conteudo p={p} />
      {historico && <HistoricoLateral aoFechar={() => setHistorico(false)} aoAbrir={p.abrir} />}
    </div>
  );
}

function Conteudo({ p }: { p: Planilha }) {
  const { catalogo } = p;
  if (catalogo.isPending) return <Carregando />;
  if (catalogo.isLoadingError) {
    return (
      <p role="alert" className="text-xs text-destructive">
        Não foi possível carregar os tipos de cálculo.{" "}
        <button type="button" className="underline" onClick={() => void catalogo.refetch()}>
          Tentar de novo
        </button>
      </p>
    );
  }
  if (p.tipo === undefined) {
    return (
      <p className="text-sm text-muted-foreground">Nenhum tipo de cálculo disponível ainda.</p>
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={catalogo} />
      <TresColunas p={p} catalogo={catalogo.data} tipo={p.tipo} />
    </>
  );
}

// a primeira conta que já calcula na área (as outras ficam no seletor da coluna 2)
function primeiroDa(area: AreaDoCalculo, itens: TipoDeCalculo[]): TipoDeCalculo | undefined {
  const daArea = itens.filter((t) => t.area === area);
  return daArea.find((t) => tipoCalculavel(t.tipo) !== null) ?? daArea[0];
}

type PropsDasColunas = { p: Planilha; catalogo: CatalogoDeCalculos; tipo: TipoDeCalculo };

function TresColunas({ p, catalogo, tipo }: PropsDasColunas) {
  const itens = catalogo.itens;
  const areas = AREAS.filter((a) => itens.some((t) => t.area === a));
  const grupos = separarGrupos(tipo);
  const escolherArea = (area: AreaDoCalculo) => {
    const novo = primeiroDa(area, itens);
    if (novo !== undefined && area !== tipo.area) p.trocarTipo(novo.tipo);
  };
  return (
    <>
      <BarraDeAreas areas={areas} ativa={tipo.area} aoEscolher={escolherArea} />
      <div className="grid min-h-0 flex-1 gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.45fr)_minmax(0,1fr)]">
        <div className={CARTAO_DA_COLUNA}>
          <ColunaContexto p={p} catalogo={catalogo} grupos={grupos} />
        </div>
        <div className={CARTAO_DA_COLUNA}>
          <ColunaParametros
            tipo={tipo}
            tiposDaArea={itens.filter((t) => t.area === tipo.area)}
            aoTrocarTipo={p.trocarTipo}
            grupos={grupos.parametros}
            valores={p.valores}
            erros={p.erros}
            tentativa={p.tentativa}
            aoMudar={p.mudar}
            aoRestaurar={p.restaurar}
            aoCalcular={p.calcular}
            calculando={p.calculo.isPending}
            calculavel={p.calculavel}
            erroDoServidor={p.calculo.error}
            refazendo={p.refazId !== null}
          />
        </div>
        <div className={CARTAO_DA_COLUNA}>
          <Resumo p={p} />
        </div>
      </div>
    </>
  );
}

function Resumo({ p }: { p: Planilha }) {
  const aberto = useCalculo(p.aberto);
  const abrindo = p.aberto !== null && aberto.isPending;
  let erro: string | null = null;
  if (p.aberto !== null && aberto.isLoadingError) {
    erro = ehStatus(aberto.error, 404)
      ? "Este cálculo não foi encontrado; pode ser de outro escritório."
      : "Não foi possível abrir o cálculo. Tente de novo.";
  }
  const calculo = p.aberto !== null && aberto.data !== undefined ? aberto.data : null;
  return (
    <ColunaResumo
      calculo={calculo}
      calculando={p.calculo.isPending || abrindo}
      erro={erro}
      aoRefazer={() => {
        if (calculo !== null) p.refazer(calculo);
      }}
    />
  );
}

function Carregando() {
  return (
    <div role="status" aria-label="Carregando os tipos de cálculo" className="contents">
      <Esqueleto className="h-12 w-full shrink-0" />
      <div className="grid min-h-0 flex-1 gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.45fr)_minmax(0,1fr)]">
        {[0, 1, 2].map((i) => (
          <Esqueleto key={i} className="h-64 w-full lg:h-full" />
        ))}
      </div>
    </div>
  );
}
