import { useState, type FormEvent } from "react";

import { ErroDaApi } from "@/api/erro";

import { useCriarTarefa, type EdicaoTarefa, type NovaTarefa } from "../api/tarefas";
import { prazoParaIso, prioridadeDe } from "../rotulos";

export type Campo =
  | "descricao"
  | "prioridade"
  | "prazo"
  | "responsavel"
  | "cliente"
  | "processo"
  | "geral";

export interface ErroDoCampo {
  campo: Campo;
  mensagem: string;
}

const POR_TITULO: Record<string, Campo> = {
  "Descrição deve ter de 1 a 500 caracteres": "descricao",
  "Prioridade inválida": "prioridade",
  "Prazo inválido": "prazo",
  "Responsável não encontrado": "responsavel",
  "Cliente não encontrado": "cliente",
  "Processo não encontrado": "processo",
};

const FALHA: ErroDoCampo = {
  campo: "geral",
  mensagem: "Não foi possível salvar a tarefa. Confira a conexão e tente de novo.",
};

export function erroDaApi(falha: Error): ErroDoCampo {
  if (!(falha instanceof ErroDaApi) || falha.titulo === undefined) return FALHA;
  if (falha.status !== 400 && falha.status !== 404 && falha.status !== 422) return FALHA;
  return { campo: POR_TITULO[falha.titulo] ?? "geral", mensagem: falha.titulo };
}

function texto(dados: FormData, nome: string): string {
  const valor = dados.get(nome);
  return typeof valor === "string" ? valor.trim() : "";
}

function descricaoDe(dados: FormData): string | ErroDoCampo {
  const descricao = texto(dados, "descricao");
  if (descricao === "") return { campo: "descricao", mensagem: "Descreva a tarefa" };
  if ([...descricao].length > 500) {
    return { campo: "descricao", mensagem: "Descrição deve ter de 1 a 500 caracteres" };
  }
  return descricao;
}

function prazoDe(
  dados: FormData,
  vazio: null | undefined,
): string | null | undefined | ErroDoCampo {
  const local = texto(dados, "prazo");
  if (local === "") return vazio;
  const prazo = prazoParaIso(local);
  return prazo === undefined ? { campo: "prazo", mensagem: "Prazo inválido" } : prazo;
}

function ehErro<T>(valor: T | ErroDoCampo): valor is ErroDoCampo {
  return typeof valor === "object" && valor !== null && "campo" in valor;
}

export function lerNova(
  dados: FormData,
  clienteId?: string,
  processoId?: string,
): NovaTarefa | ErroDoCampo {
  const descricao = descricaoDe(dados);
  if (ehErro(descricao)) return descricao;
  const prazo = prazoDe(dados, undefined);
  if (ehErro(prazo)) return prazo;
  const responsavelId = texto(dados, "responsavelId");
  return {
    descricao,
    prioridade: prioridadeDe(texto(dados, "prioridade")),
    responsavelId: responsavelId === "" ? undefined : responsavelId,
    prazo: prazo ?? undefined,
    clienteId,
    processoId,
  };
}

export function lerEdicao(dados: FormData): EdicaoTarefa | ErroDoCampo {
  const descricao = descricaoDe(dados);
  if (ehErro(descricao)) return descricao;
  const prazo = prazoDe(dados, null);
  if (ehErro(prazo)) return prazo;
  const responsavelId = texto(dados, "responsavelId");
  return {
    descricao,
    prioridade: prioridadeDe(texto(dados, "prioridade")),
    responsavelId: responsavelId === "" ? null : responsavelId,
    prazo,
  };
}

export function useEnvio(aoFechar: () => void, clienteId?: string, processoId?: string) {
  const [erro, setErro] = useState<ErroDoCampo>();
  const [chave] = useState(() => crypto.randomUUID());
  const criar = useCriarTarefa();
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const nova = lerNova(new FormData(evento.currentTarget), clienteId, processoId);
    if (ehErro(nova)) return setErro(nova);
    setErro(undefined);
    criar.mutate(
      { nova, chave },
      { onSuccess: aoFechar, onError: (falha) => setErro(erroDaApi(falha)) },
    );
  };
  const erroDe = (campo: Campo) => (erro?.campo === campo ? erro.mensagem : undefined);
  return { enviar, erroDe, enviando: criar.isPending };
}
