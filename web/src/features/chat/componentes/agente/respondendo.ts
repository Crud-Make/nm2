import { skipToken, useQuery } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import type { MensagemChat } from "../../api/mensagens";

export const ESPERA_MAXIMA_MS = 90_000;

// "Agente da equipe está respondendo…" depois de a pessoa enviar, até chegar mensagem do agente
// mais nova que a enviada (o SSE chat.mensagem relê as mensagens) ou passar 90 s: aí só some
export function useRespondendo(mensagens: MensagemChat[]) {
  const [enviada, setEnviada] = useState<string>();
  useEffect(() => {
    if (enviada === undefined) return;
    const relogio = setTimeout(() => setEnviada(undefined), ESPERA_MAXIMA_MS);
    return () => clearTimeout(relogio);
  }, [enviada]);
  const limite =
    enviada === undefined ? undefined : new Date(enviada).getTime();
  const chegou =
    limite !== undefined &&
    mensagens.some(
      (m) => m.doAgente === true && new Date(m.criadaEm).getTime() >= limite,
    );
  return {
    respondendo: limite !== undefined && !chegou,
    aoEnviar: (m: MensagemChat) => setEnviada(m.criadaEm),
  };
}

// texto parcial que o SSE chat.mensagem_parcial grava (useTempoReal); some quando a resposta final chega
export function useParcial(conversaId: string, respondendo: boolean) {
  const q = useQuery<{ mensagemId: string; texto: string }>({
    queryKey: ["chat", "parcial", conversaId],
    queryFn: skipToken,
  });
  return respondendo ? q.data?.texto : undefined;
}
