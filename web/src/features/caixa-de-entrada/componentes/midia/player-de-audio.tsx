import { cn } from "cn";
import { type SyntheticEvent, useRef, useState } from "react";

import { enderecoDaMidia } from "../../api/midia";
import { duracaoLegivel } from "../../regras/midia";
import { IconeMicrofone, IconePausa, IconePlay } from "./icones-de-midia";

interface Props {
  mensagemId: string;
  voz: boolean;
  tocada: boolean;
  aoFalhar: () => void;
}

function useAudio() {
  const audio = useRef<HTMLAudioElement>(null);
  const [tocando, setTocando] = useState(false);
  const [posicao, setPosicao] = useState(0);
  const [duracao, setDuracao] = useState(0);
  function alternar() {
    const elemento = audio.current;
    if (elemento === null) return;
    if (!elemento.paused) return elemento.pause();
    elemento.play().catch(() => setTocando(false));
  }
  function irPara(segundos: number) {
    if (audio.current !== null) audio.current.currentTime = segundos;
  }
  const eventos = {
    onPlay: () => setTocando(true),
    onPause: () => setTocando(false),
    onEnded: () => setPosicao(0),
    onTimeUpdate: (evento: SyntheticEvent<HTMLAudioElement>) =>
      setPosicao(evento.currentTarget.currentTime),
    onLoadedMetadata: (evento: SyntheticEvent<HTMLAudioElement>) =>
      setDuracao(evento.currentTarget.duration),
  };
  return { audio, tocando, posicao, duracao, alternar, irPara, eventos };
}

const classeDoBotao =
  "grid size-8 shrink-0 place-items-center rounded-full text-texto-2 hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

// play, barra e tempo, como no WhatsApp; nota de voz leva o microfone, azul quando o cliente já ouviu
export function PlayerDeAudio({ mensagemId, voz, tocada, aoFalhar }: Props) {
  const { audio, tocando, posicao, duracao, alternar, irPara, eventos } =
    useAudio();
  return (
    <div className="flex w-64 max-w-full items-center gap-2 py-1">
      {voz && (
        <span
          role="img"
          aria-label={tocada ? "Nota de voz ouvida" : "Nota de voz"}
        >
          <IconeMicrofone
            className={cn(tocada ? "text-lido" : "text-muted-foreground")}
          />
        </span>
      )}
      <button
        type="button"
        aria-label={tocando ? "Pausar áudio" : "Tocar áudio"}
        onClick={alternar}
        className={classeDoBotao}
      >
        {tocando ? <IconePausa /> : <IconePlay />}
      </button>
      <input
        type="range"
        aria-label="Posição do áudio"
        min={0}
        max={Number.isFinite(duracao) ? duracao : 0}
        step="any"
        value={posicao}
        onChange={(evento) => irPara(Number(evento.target.value))}
        className="h-1 min-w-0 flex-1 cursor-pointer accent-canal-acento"
      />
      <span className="w-9 text-right text-[11px] text-muted-foreground tabular-nums">
        {duracaoLegivel(tocando || posicao > 0 ? posicao : duracao)}
      </span>
      <audio
        ref={audio}
        src={enderecoDaMidia(mensagemId)}
        preload="metadata"
        onError={aoFalhar}
        {...eventos}
      />
    </div>
  );
}
