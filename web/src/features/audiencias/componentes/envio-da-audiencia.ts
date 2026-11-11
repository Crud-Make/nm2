import { useState, type FormEvent } from "react";

import { ErroDaApi } from "@/api/erro";

import { useCadastrarAudiencia, type NovaAudiencia } from "../api/audiencias";
import { paraIso } from "../datas";
import { TIPOS, type TipoAudiencia } from "../rotulos";

export type Campo = "cliente" | "tipo" | "data" | "processo" | "responsavel" | "geral";
export interface ErroDoCampo {
  campo: Campo;
  mensagem: string;
}

// os títulos do 422 (back/internal/audiencia/criar.go) apontam o campo
const CAMPO_DO_TITULO: Record<string, Campo> = {
  "Selecione o cliente": "cliente",
  "Selecione o tipo de audiência": "tipo",
  "Preencha data e hora": "data",
  "Processo não é do escritório": "processo",
  "Cliente ou responsável não é do escritório": "responsavel",
};

const FALHA: ErroDoCampo = {
  campo: "geral",
  mensagem: "Não foi possível cadastrar a audiência. Confira a conexão e tente de novo.",
};

function texto(dados: FormData, nome: string): string {
  const valor = dados.get(nome);
  return typeof valor === "string" ? valor.trim() : "";
}

function opcional(dados: FormData, nome: string): string | undefined {
  const valor = texto(dados, nome);
  return valor === "" ? undefined : valor;
}

// confere os obrigatórios com as mensagens do NM ONE (spec 033, cenário 3)
function montar(dados: FormData, clienteId?: string): NovaAudiencia | ErroDoCampo {
  const tipo = Object.keys(TIPOS).find((t): t is TipoAudiencia => t === texto(dados, "tipo"));
  const data = texto(dados, "data");
  const hora = texto(dados, "hora");
  if (clienteId === undefined) return { campo: "cliente", mensagem: "Selecione o cliente" };
  if (tipo === undefined) return { campo: "tipo", mensagem: "Selecione o tipo de audiência" };
  if (data === "" || hora === "") return { campo: "data", mensagem: "Preencha data e hora" };
  return {
    clienteId,
    numeroProcesso: opcional(dados, "numeroProcesso"),
    tipo,
    dataHora: paraIso(data, hora),
    local: opcional(dados, "local"),
    link: opcional(dados, "link"),
    advogadoId: opcional(dados, "advogadoId"),
    colaboradorId: opcional(dados, "colaboradorId"),
  };
}

function erroDaApi(falha: Error): ErroDoCampo {
  const titulo = falha instanceof ErroDaApi ? falha.titulo : undefined;
  const campo = titulo === undefined ? undefined : CAMPO_DO_TITULO[titulo];
  return campo === undefined || titulo === undefined ? FALHA : { campo, mensagem: titulo };
}

export function useEnvio(clienteId: string | undefined, aoCadastrar: () => void) {
  const [erro, setErro] = useState<ErroDoCampo>();
  // uma chave por formulário aberto: repetir o envio não cria outra audiência
  const [chave] = useState(() => crypto.randomUUID());
  const cadastrar = useCadastrarAudiencia();
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const nova = montar(new FormData(evento.currentTarget), clienteId);
    if ("campo" in nova) return setErro(nova);
    setErro(undefined);
    cadastrar.mutate(
      { nova, chave },
      { onSuccess: aoCadastrar, onError: (falha) => setErro(erroDaApi(falha)) },
    );
  };
  const erroDe = (campo: Campo) => (erro?.campo === campo ? erro.mensagem : undefined);
  return { enviar, erroDe, enviando: cadastrar.isPending };
}
