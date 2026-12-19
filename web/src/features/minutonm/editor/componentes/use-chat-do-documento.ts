import { useState } from "react";

import { ehStatus, ErroDaApi } from "@/api/erro";

import {
  useConversa,
  useEnviarMensagem,
  useRecarregarConversa,
} from "../../api/conversa";
import {
  useAlteracoes,
  useDecidirAlteracao,
  useDecidirTodas,
  type Decisao,
} from "../api/alteracoes";
import type { Salvamento } from "./use-salvar";

// a conversa e as alterações da minuta aberta; cada resposta nova relê as alterações
export function useChatDoDocumento(minutaId: string) {
  const conversa = useConversa(minutaId);
  const respondidas =
    conversa.data?.mensagens.filter((m) => m.estado === "respondida").length ??
    0;
  const alteracoes = useAlteracoes(minutaId, respondidas);
  return { conversa, alteracoes };
}

export type ChatDaMinuta = ReturnType<typeof useChatDoDocumento>;

function avisoDoEnvio(erro: unknown): string {
  if (ehStatus(erro, 409)) {
    return "A resposta anterior ainda está sendo escrita ou a minuta mudou de estado. Recarregamos a conversa.";
  }
  // 422: texto da minuta e pedido juntos passam de 50 mil caracteres, ou o chat encheu
  if (ehStatus(erro, 413) || ehStatus(erro, 422)) {
    return "O pedido não coube: a minuta e o pedido juntos vão até 50 mil caracteres e o chat até 200 mensagens. Peça um trecho de cada vez.";
  }
  if (ehStatus(erro, 429))
    return "Muitos pedidos seguidos. Espere um minuto e mande de novo.";
  return "Não foi possível mandar o pedido. Confira a conexão e mande de novo.";
}

// a chave vale para um pedido: repetir o mesmo texto após queda de conexão reusa a chave
export function useMandarNoDocumento(minutaId: string) {
  const enviar = useEnviarMensagem(minutaId);
  const recarregar = useRecarregarConversa(minutaId);
  const [pendente, setPendente] = useState<{
    texto: string;
    chave: string;
  } | null>(null);
  const [aviso, setAviso] = useState<string | null>(null);
  const mandar = (texto: string, aoMandar: () => void) => {
    setAviso(null);
    const chave =
      pendente?.texto === texto ? pendente.chave : crypto.randomUUID();
    setPendente({ texto, chave });
    enviar.mutate(
      { texto, chaveIdempotencia: chave },
      {
        onSuccess: () => {
          setPendente(null);
          aoMandar();
        },
        onError: (erro) => {
          if (erro instanceof ErroDaApi) setPendente(null);
          if (ehStatus(erro, 409)) void recarregar();
          setAviso(avisoDoEnvio(erro));
        },
      },
    );
  };
  return { mandar, mandando: enviar.isPending, aviso };
}

const AVISO_DO_CONFLITO =
  "A minuta mudou depois da proposta. Recarregamos o texto e as alterações; confira de novo.";

// aceitar grava versão nova no servidor: o texto da tela passa a ser o dela.
// 409: a versão mudou ou a alteração já foi decidida; relê tudo, sem apagar texto ainda não salvo
export function useDecisoes(minutaId: string, salvamento: Salvamento) {
  const uma = useDecidirAlteracao(minutaId);
  const todas = useDecidirTodas(minutaId);
  const recarregarConversa = useRecarregarConversa(minutaId);
  const [aviso, setAviso] = useState<string | null>(null);
  // as outras pendentes passam para a versão nova ou vencem: a conversa relê junto
  const aoDecidir = (decisao: Decisao) => ({
    onSettled: () => void recarregarConversa(),
    onSuccess: () => {
      if (decisao === "aceitar") void salvamento.trazerDoServidor();
    },
    onError: (erro: Error) => {
      if (!ehStatus(erro, 409)) {
        setAviso("Não deu para registrar a decisão. Tente de novo.");
        return;
      }
      setAviso(AVISO_DO_CONFLITO);
      if (!salvamento.sujo) void salvamento.trazerDoServidor();
    },
  });
  return {
    decidir: (aid: string, decisao: Decisao) => {
      setAviso(null);
      uma.mutate({ aid, decisao }, aoDecidir(decisao));
    },
    decidirTodas: (decisao: Decisao) => {
      setAviso(null);
      todas.mutate(decisao, aoDecidir(decisao));
    },
    ocupado: uma.isPending || todas.isPending,
    aviso,
  };
}

export type Decisoes = ReturnType<typeof useDecisoes>;
