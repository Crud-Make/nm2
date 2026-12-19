import { useCallback, useState } from "react";

import type { Mensagem } from "@/api/tipos";

import {
  useDescartarEnvio,
  useEnviar,
  useEnviosDaConversa,
  type Envio,
} from "../../api/envio";
import { enviosReenviaveis, mensagensOtimistas } from "../../regras/otimista";

export type Pedido = (
  | { tipo: "texto"; texto: string }
  | { tipo: "midia"; arquivo: File; legenda?: string; voz: boolean }
  | {
      tipo: "template";
      templateId: string;
      variaveis: Record<string, string>;
      texto: string;
    }
) & { confirmarBloqueado?: boolean };

export interface Bloqueio {
  pendente: Pedido | null;
  confirmar: () => void;
  cancelar: () => void;
}

export type Enviar = (pedido: Pedido) => void;

// junta o envio (rodapé) e o que ele mostra no histórico: as otimistas e o "tentar de novo"
export function useEnvioDaConversa(
  conversaId: string,
  autorNome: string,
  bloqueado: boolean,
) {
  const mutar = useEnviar(conversaId);
  const descartar = useDescartarEnvio();
  const envios = useEnviosDaConversa(conversaId);
  const reenviaveis = enviosReenviaveis(envios);

  // cliente que pediu para parar: o envio espera a pessoa confirmar (spec 008, cenário 6)
  const [pendente, setPendente] = useState<Pedido | null>(null);

  const despachar: Enviar = useCallback(
    (pedido) => {
      const envio: Envio = {
        ...pedido,
        conversaId,
        autorNome,
        chave: crypto.randomUUID(),
      };
      mutar(envio);
    },
    [mutar, conversaId, autorNome],
  );
  const enviar: Enviar = (pedido) => {
    if (bloqueado && pedido.confirmarBloqueado !== true) setPendente(pedido);
    else despachar(pedido);
  };
  const bloqueio: Bloqueio = {
    pendente,
    confirmar: () => {
      if (pendente !== null)
        despachar({ ...pendente, confirmarBloqueado: true });
      setPendente(null);
    },
    cancelar: () => setPendente(null),
  };

  // nunca reenvia sozinho; no clique, a mesma chave (spec 005, cenários 12 e 13)
  function tentarDeNovo(mensagem: Mensagem): (() => void) | undefined {
    const envio = reenviaveis.get(mensagem.id);
    if (envio === undefined) return undefined;
    return () => {
      descartar(envio);
      mutar(envio);
    };
  }

  return {
    enviar,
    bloqueio,
    otimistas: mensagensOtimistas(envios),
    tentarDeNovo,
  };
}

export type EnvioDaConversa = ReturnType<typeof useEnvioDaConversa>;
