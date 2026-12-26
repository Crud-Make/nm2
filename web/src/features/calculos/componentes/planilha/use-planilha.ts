import { useState } from "react";

import {
  tipoCalculavel,
  useCalcular,
  useTiposDeCalculo,
  type Calculo,
  type CalculoResumo,
  type PedidoDeCalculo,
  type TipoDeCalculo,
} from "../../api/planilha";
import { AREAS } from "./areas";
import { montarFormulario } from "./montar";
import { valoresIniciais, type Erros, type Valor, type Valores } from "./valores";

// o processo (e o cliente dele) a que o cálculo fica ligado, para anexar depois
export type Vinculo = { processoId: string | null; clienteId: string | null; rotulo: string };

type Envio = {
  tipo: TipoDeCalculo;
  valores: Valores;
  observacoes: string;
  vinculo: Vinculo | null;
  refazId: string | null;
};

export const LIMITE_DAS_OBSERVACOES = 4000;

type Rascunho = { tipo: string; valores: Valores };
type Junto = Pick<Envio, "observacoes" | "vinculo" | "refazId">;

function valoresAtuais(tipo: TipoDeCalculo | undefined, rascunho: Rascunho | null): Valores {
  if (tipo === undefined) return {};
  return rascunho?.tipo === tipo.tipo ? rascunho.valores : valoresIniciais(tipo);
}

// sem escolha, abre no primeiro tipo que já calcula na ordem da barra de áreas (trabalhista antes)
function tipoEscolhido(itens: TipoDeCalculo[], escolhido: string | null) {
  const naOrdem = [...itens].sort((a, b) => AREAS.indexOf(a.area) - AREAS.indexOf(b.area));
  return (
    itens.find((t) => t.tipo === escolhido) ??
    naOrdem.find((t) => tipoCalculavel(t.tipo) !== null) ??
    naOrdem[0]
  );
}

type MudarJunto = (f: (j: Junto) => Junto) => void;

function acoesDoJunto(setJunto: MudarJunto) {
  return {
    setVinculo: (vinculo: Vinculo | null) => setJunto((j) => ({ ...j, vinculo })),
    setObservacoes: (t: string) =>
      setJunto((j) => ({ ...j, observacoes: t.slice(0, LIMITE_DAS_OBSERVACOES) })),
    limparJunto: () => setJunto(() => ({ observacoes: "", vinculo: null, refazId: null })),
  };
}

// o que foi digitado, na forma da tela; trocar de tipo recomeça dos padrões do catálogo
function useRascunho(itens: TipoDeCalculo[], tipoInicial: string | null) {
  const [escolhido, setEscolhido] = useState<string | null>(tipoInicial);
  const [rascunho, setRascunho] = useState<Rascunho | null>(null);
  const [junto, setJunto] = useState<Junto>({ observacoes: "", vinculo: null, refazId: null });
  const tipo = tipoEscolhido(itens, escolhido);
  const valores = valoresAtuais(tipo, rascunho);

  // devolve o envio já montado, para mandar sem esperar o estado novo
  function carregar(c: Calculo): Envio | null {
    const e = envioGravado(itens, c);
    if (e === null) return null;
    setEscolhido(e.tipo.tipo);
    setRascunho({ tipo: e.tipo.tipo, valores: e.valores });
    setJunto({ observacoes: e.observacoes, vinculo: e.vinculo, refazId: e.refazId });
    return e;
  }

  return {
    ...junto,
    tipo,
    valores,
    carregar,
    ...acoesDoJunto(setJunto),
    trocarTipo: (novo: string) => {
      setEscolhido(novo);
      setRascunho(null);
      setJunto((j) => ({ ...j, refazId: null }));
    },
    // o rascunho do navegador volta de uma vez (mudar campo a campo perderia as chamadas seguidas)
    restaurar: (v: Valores) => {
      if (tipo !== undefined) setRascunho({ tipo: tipo.tipo, valores: v });
    },
    mudar: (chave: string, v: Valor) => {
      if (tipo !== undefined) setRascunho({ tipo: tipo.tipo, valores: { ...valores, [chave]: v } });
    },
    envio: (): Envio | null => (tipo === undefined ? null : { ...junto, tipo, valores }),
  };
}

// o envio ao motor: erros locais, a tentativa e o cálculo aberto na coluna 3
function useEnvio(abertoInicial: string | null) {
  const calculo = useCalcular();
  const [errosLocais, setErrosLocais] = useState<Erros>({});
  const [aberto, setAberto] = useState<string | null>(abertoInicial);
  // cada "Calcular" conta uma tentativa: o foco vai ao primeiro campo com erro mesmo se o erro repetir
  const [tentativa, setTentativa] = useState(0);
  const campo = calculo.error?.campo;
  return {
    calculo,
    aberto,
    setAberto,
    tentativa,
    erros:
      campo === undefined ? errosLocais : { ...errosLocais, [campo]: calculo.error?.message ?? "" },
    enviar: (e: Envio | null) => {
      if (e === null) return;
      const { pedido, erros } = pedidoDe(e);
      setErrosLocais(erros);
      setTentativa((t) => t + 1);
      if (pedido !== null) calculo.mutate(pedido, { onSuccess: (c) => setAberto(c.id) });
    },
    // o resumo volta ao estado de antes (ou mostra o cálculo dado) e os erros somem
    recomecar: (id: string | null, zerarTentativa = false) => {
      setErrosLocais({});
      setAberto(id);
      if (zerarTentativa) setTentativa(0);
      calculo.reset();
    },
  };
}

/*
 * Estado da planilha: o formulário, o processo e o cálculo aberto. A conta é do servidor; aqui
 * só se monta o formulário do contrato e se mostra a resposta.
 */
export function usePlanilha(
  tipoInicial: string | null = null,
  abertoInicial: string | null = null,
) {
  const catalogo = useTiposDeCalculo();
  const r = useRascunho(catalogo.data?.itens ?? [], tipoInicial);
  const { enviar, recomecar, ...envio } = useEnvio(abertoInicial);
  return {
    ...r,
    ...envio,
    catalogo,
    calculavel: r.tipo !== undefined && tipoCalculavel(r.tipo.tipo) !== null,
    trocarTipo: (novo: string) => {
      r.trocarTipo(novo);
      recomecar(null);
    },
    // "Novo cálculo": o mesmo tipo, com os padrões do catálogo, sem processo e sem resultado
    novo: () => {
      if (r.tipo !== undefined) r.trocarTipo(r.tipo.tipo);
      r.limparJunto();
      recomecar(null, true);
    },
    // do histórico: o resumo mostra o gravado; o formulário só troca se o tipo for outro
    abrir: (c: CalculoResumo) => {
      if (c.tipo !== r.tipo?.tipo) r.trocarTipo(c.tipo);
      recomecar(c.id);
    },
    // refazer: o formulário gravado volta para a tela e vai de novo ao motor, com as regras atuais
    refazer: (c: Calculo) => enviar(r.carregar(c)),
    calcular: () => enviar(r.envio()),
  };
}

// o corpo do calcular, ou os erros locais com a mesma chave que o servidor usaria
function pedidoDe(e: Envio): { pedido: PedidoDeCalculo | null; erros: Erros } {
  const tipo = tipoCalculavel(e.tipo.tipo);
  const { formulario, erros } = montarFormulario(e.tipo, e.valores);
  if (tipo === null || Object.keys(erros).length > 0) return { pedido: null, erros };
  const observacoes = e.observacoes.trim() === "" ? null : e.observacoes.trim();
  const processoId = e.vinculo?.processoId ?? null;
  const clienteId = e.vinculo?.clienteId ?? null;
  return {
    pedido: {
      tipo,
      formulario,
      observacoes,
      processoId,
      clienteId,
      refazId: e.refazId,
      origem: "tela",
    },
    erros,
  };
}

function envioGravado(itens: TipoDeCalculo[], c: Calculo): Envio | null {
  const tipo = itens.find((t) => t.tipo === c.tipo);
  if (tipo === undefined) return null;
  return {
    tipo,
    valores: valoresIniciais(tipo, c.formulario),
    observacoes: c.observacoes ?? "",
    vinculo: c.processoId === null && c.clienteId === null ? null : vinculoGravado(c),
    refazId: c.id,
  };
}

function vinculoGravado(c: Calculo): Vinculo {
  return {
    processoId: c.processoId,
    clienteId: c.clienteId,
    rotulo: c.processoId !== null ? "Processo do cálculo original" : "Cliente do cálculo original",
  };
}

export type Planilha = ReturnType<typeof usePlanilha>;
