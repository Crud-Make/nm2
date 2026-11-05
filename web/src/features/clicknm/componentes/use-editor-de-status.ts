import { useState } from "react";

import { ErroDoStatus, useGravarStatus, type PedidoDeStatus } from "../api/status";
import type { ConjuntoStatus, DonoTipo, Grupo, ModeloStatus, Status } from "../api/tipos";
import {
  entradasDe,
  mapaInicial,
  montarMapa,
  problemaDoRascunho,
  rascunhoDe,
  statusQueSaem,
  type Rascunho,
} from "../mapa";
import { ordenarStatus } from "../regras";

export interface PassoDoMapa {
  escolhas: Record<string, string>;
  faltam: string[];
}

interface Entrada {
  donoTipo: DonoTipo;
  donoId: string;
  conjunto: ConjuntoStatus;
  doPai: readonly Status[];
  aoGravar: () => void;
}

// herdado: os status do pai viram cópias novas (sem id) se a pessoa passar a usar os próprios
function rascunhoInicial(conjunto: ConjuntoStatus): Rascunho[] {
  const base = rascunhoDe(ordenarStatus(conjunto.itens));
  return conjunto.herdado ? base.map(({ id: _id, ...resto }) => resto) : base;
}

function copiaDoModelo(modelo: ModeloStatus): Rascunho[] {
  return ordenarStatus(modelo.itens).map((s) => ({
    chave: crypto.randomUUID(),
    nome: s.nome,
    cor: s.cor,
    grupo: s.grupo,
  }));
}

function mensagemDoErro(erro: Error) {
  if (erro instanceof ErroDoStatus && erro.titulo !== undefined) return erro.titulo;
  return "Não foi possível gravar os status. Confira a conexão e tente de novo.";
}

interface Estado {
  proprios: boolean;
  rascunho: Rascunho[];
  mapa: PassoDoMapa | null;
}

function pedidoDe(
  { proprios, rascunho }: Estado,
  mapa: ReturnType<typeof montarMapa>,
): PedidoDeStatus {
  const pedido: PedidoDeStatus = proprios
    ? { proprios, status: entradasDe(rascunho) }
    : { proprios };
  if (mapa.length > 0) pedido.mapa = mapa;
  return pedido;
}

interface Contexto {
  estado: Estado;
  saem: readonly Status[];
  destinos: readonly Rascunho[];
  setErro: (erro: string | undefined) => void;
  mostrarMapa: (faltam: string[]) => void;
}

function useGravar(e: Entrada, { estado, saem, destinos, setErro, mostrarMapa }: Contexto) {
  const gravacao = useGravarStatus();
  const { proprios, rascunho, mapa } = estado;
  const gravar = () => {
    const problema = proprios ? problemaDoRascunho(rascunho) : undefined;
    setErro(problema);
    if (problema !== undefined) return;
    if (saem.length > 0 && mapa === null) return mostrarMapa([]);
    const pedido = pedidoDe(estado, montarMapa(saem, mapa?.escolhas ?? {}, destinos));
    gravacao.mutate(
      { donoTipo: e.donoTipo, id: e.donoId, pedido },
      {
        onSuccess: e.aoGravar,
        onError: (falha) => {
          setErro(mensagemDoErro(falha));
          if (falha instanceof ErroDoStatus && falha.faltam.length > 0) mostrarMapa(falha.faltam);
        },
      },
    );
  };

  return { gravar, pendente: gravacao.isPending };
}

export function useEditorDeStatus(e: Entrada) {
  const [estado, setEstado] = useState<Estado>(() => ({
    proprios: !e.conjunto.herdado,
    rascunho: rascunhoInicial(e.conjunto),
    mapa: null,
  }));
  const [erro, setErro] = useState<string>();
  const { proprios, rascunho } = estado;
  const destinos = proprios ? rascunho : rascunhoDe(e.doPai);
  const saem = saindo(proprios, e.conjunto, rascunho);
  const mudar = (parte: Partial<Estado>) =>
    setEstado((antes) => ({ ...antes, mapa: null, ...parte }));
  const mostrarMapa = (faltam: string[]) =>
    setEstado((antes) => ({
      ...antes,
      mapa: { escolhas: antes.mapa?.escolhas ?? mapaInicial(saem, destinos), faltam },
    }));

  const { gravar, pendente } = useGravar(e, { estado, saem, destinos, setErro, mostrarMapa });
  const escolher = (deId: string, chave: string) =>
    setEstado((antes) => ({
      ...antes,
      mapa: antes.mapa && { ...antes.mapa, escolhas: { ...antes.mapa.escolhas, [deId]: chave } },
    }));
  return {
    ...estado,
    erro,
    saem,
    destinos,
    pendente,
    semMudanca: !proprios && e.conjunto.herdado,
    gravar,
    escolher,
    setRascunho: (novo: Rascunho[]) => mudar({ rascunho: novo }),
    mudarModo: (novo: boolean) => mudar({ proprios: novo }),
    aplicarModelo: (modelo: ModeloStatus) =>
      mudar({ proprios: true, rascunho: copiaDoModelo(modelo) }),
  };
}

function saindo(proprios: boolean, conjunto: ConjuntoStatus, rascunho: readonly Rascunho[]) {
  if (!proprios) return conjunto.herdado ? [] : conjunto.itens;
  return conjunto.herdado ? conjunto.itens : statusQueSaem(conjunto.itens, rascunho);
}

export function novoStatus(grupo: Grupo): Rascunho {
  return { chave: crypto.randomUUID(), nome: "", cor: "#6b7280", grupo };
}
