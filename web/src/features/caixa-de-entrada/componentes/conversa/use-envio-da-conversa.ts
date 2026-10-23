import { useCallback } from "react";

import type { Mensagem } from "@/api/tipos";

import { useDescartarEnvio, useEnviar, useEnviosDaConversa, type Envio } from "../../api/envio";
import { enviosReenviaveis, mensagensOtimistas } from "../../regras/otimista";

type Pedido =
  | { tipo: "texto"; texto: string }
  | { tipo: "midia"; arquivo: File; legenda?: string; voz: boolean };

export type Enviar = (pedido: Pedido) => void;

// junta o envio (rodapé) e o que ele mostra no histórico: as otimistas e o "tentar de novo"
export function useEnvioDaConversa(conversaId: string, autorNome: string) {
  const mutar = useEnviar(conversaId);
  const descartar = useDescartarEnvio();
  const envios = useEnviosDaConversa(conversaId);
  const reenviaveis = enviosReenviaveis(envios);

  const enviar: Enviar = useCallback(
    (pedido) => {
      const envio: Envio = { ...pedido, conversaId, autorNome, chave: crypto.randomUUID() };
      mutar(envio);
    },
    [mutar, conversaId, autorNome],
  );

  // nunca reenvia sozinho; no clique, a mesma chave (spec 005, cenários 12 e 13)
  function tentarDeNovo(mensagem: Mensagem): (() => void) | undefined {
    const envio = reenviaveis.get(mensagem.id);
    if (envio === undefined) return undefined;
    return () => {
      descartar(envio);
      mutar(envio);
    };
  }

  return { enviar, otimistas: mensagensOtimistas(envios), tentarDeNovo };
}

export type EnvioDaConversa = ReturnType<typeof useEnvioDaConversa>;
