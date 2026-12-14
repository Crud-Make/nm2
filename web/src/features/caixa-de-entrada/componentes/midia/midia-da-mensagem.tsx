import { useState } from "react";

import type { Mensagem } from "@/api/tipos";

import { enderecoDaMidia } from "../../api/midia";
import type { TipoDeMidia } from "../../regras/conteudo";
import {
  avisoDaSituacao,
  type Midia,
  situacaoDaMidia,
} from "../../regras/midia";
import { DocumentoDaMensagem } from "./documento-da-mensagem";
import { ImagemDaMensagem } from "./imagem-da-mensagem";
import { PlayerDeAudio } from "./player-de-audio";

interface Props {
  mensagem: Mensagem;
  tipo: TipoDeMidia;
  midia: Midia;
  legenda?: string;
}

const descricaoPadrao: Record<TipoDeMidia, string> = {
  imagem: "Imagem",
  video: "Vídeo",
  audio: "Áudio",
  documento: "Documento",
};

// imagem, vídeo, áudio ou documento (spec 005, cenários 16 e 17); o arquivo que não abre vira "mídia indisponível"
export function MidiaDaMensagem(props: Props) {
  const { mensagem, tipo, midia } = props;
  const [falhou, setFalhou] = useState(false);
  const situacao = falhou ? "indisponivel" : situacaoDaMidia(mensagem, midia);
  if (tipo === "documento") {
    const pronta = situacao === "pronta";
    return (
      <DocumentoDaMensagem
        midia={midia}
        mensagemId={pronta ? mensagem.id : undefined}
        aviso={pronta ? undefined : avisoDaSituacao[situacao]}
      />
    );
  }
  if (situacao !== "pronta") {
    return (
      <p
        role="status"
        className="grid h-24 w-64 max-w-full place-items-center rounded-md bg-pairar text-xs text-muted-foreground"
      >
        {`${descricaoPadrao[tipo]}: ${avisoDaSituacao[situacao].toLowerCase()}`}
      </p>
    );
  }
  return <MidiaPronta {...props} aoFalhar={() => setFalhou(true)} />;
}

function MidiaPronta({
  mensagem,
  tipo,
  midia,
  legenda,
  aoFalhar,
}: Props & { aoFalhar: () => void }) {
  if (tipo === "imagem")
    return (
      <ImagemDaMensagem
        mensagemId={mensagem.id}
        descricao={legenda ?? descricaoPadrao.imagem}
        aoFalhar={aoFalhar}
      />
    );
  if (tipo === "audio")
    return (
      <PlayerDeAudio
        mensagemId={mensagem.id}
        voz={midia.voz === true}
        tocada={mensagem.status === "tocada"}
        aoFalhar={aoFalhar}
      />
    );
  return (
    <video
      src={enderecoDaMidia(mensagem.id)}
      controls
      preload="metadata"
      aria-label={legenda === undefined ? "Vídeo" : `Vídeo: ${legenda}`}
      onError={aoFalhar}
      className="max-h-80 w-72 max-w-full rounded-md bg-black"
    />
  );
}
