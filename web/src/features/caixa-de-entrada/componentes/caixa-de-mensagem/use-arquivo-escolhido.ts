import { useEffect, useState } from "react";

import type { Canal } from "@/api/tipos";

import { ehFotoOuVideo, motivoDeRecusa } from "../../regras/limites";
import type { Enviar } from "../conversa/use-envio-da-conversa";

export interface Previa {
  arquivo: File;
  url: string;
}

// vale para o clipe e para o arquivo arrastado: recusa na tela antes de subir (cenário 5);
// foto e vídeo passam pela prévia com legenda (cenário 4); documento vai direto
export function useArquivoEscolhido(canal: Canal, enviar: Enviar) {
  const [previa, setPrevia] = useState<Previa | null>(null);
  const [recusa, setRecusa] = useState<string | undefined>(undefined);

  useEffect(() => {
    if (previa === null) return;
    return () => URL.revokeObjectURL(previa.url);
  }, [previa]);

  function escolher(arquivo: File) {
    const motivo = motivoDeRecusa(canal, arquivo);
    setRecusa(motivo);
    if (motivo !== undefined) return;
    if (ehFotoOuVideo(arquivo.type))
      return setPrevia({ arquivo, url: URL.createObjectURL(arquivo) });
    enviar({ tipo: "midia", arquivo, voz: false });
  }

  function fecharPrevia(legenda?: string) {
    if (previa !== null && legenda !== undefined) {
      enviar({
        tipo: "midia",
        arquivo: previa.arquivo,
        legenda: legenda.trim(),
        voz: false,
      });
    }
    setPrevia(null);
  }

  return {
    previa,
    recusa,
    escolher,
    fecharPrevia,
    esquecerRecusa: () => setRecusa(undefined),
  };
}

export type ArquivoEscolhido = ReturnType<typeof useArquivoEscolhido>;
