import { useEffect, useRef, useState } from "react";

import { Button } from "@/ui/button";

import { AUDIO_MAX_S } from "../api/anexos";

// junta os pedaços e entrega o arquivo ao parar; o rótulo do tipo não importa: o servidor
// detecta pelos bytes e converte para m4a (spec 041, item 12)
function gravar(
  fluxo: MediaStream,
  aoFim: (arquivo: File | undefined) => void,
): MediaRecorder {
  const pedacos: Blob[] = [];
  const r = new MediaRecorder(fluxo);
  r.ondataavailable = (e) => e.data.size > 0 && pedacos.push(e.data);
  r.onstop = () => {
    fluxo.getTracks().forEach((t) => t.stop());
    const tipo = r.mimeType || "audio/webm";
    aoFim(
      pedacos.length === 0
        ? undefined
        : new File(pedacos, `audio-${Date.now()}`, { type: tipo }),
    );
  };
  r.start();
  return r;
}

interface Estado {
  cancelado: boolean;
  inicio: number;
  relogio: number;
  r: MediaRecorder | undefined;
}

function pararTudo(g: Estado, cancelar: boolean) {
  g.cancelado = cancelar;
  clearInterval(g.relogio);
  if (g.r?.state === "recording") g.r.stop();
}

// Clique para começar e para parar, como no GravadorAudio do NM ONE; para sozinho em 10 min.
function useGravador(aoGravar: (arquivo: File, segundos: number) => void) {
  const [segundos, setSegundos] = useState<number>();
  const [erro, setErro] = useState<string>();
  const estado = useRef<Estado>({
    cancelado: false,
    inicio: 0,
    relogio: 0,
    r: undefined,
  });

  const encerrar = (cancelar: boolean) => {
    pararTudo(estado.current, cancelar);
    setSegundos(undefined);
  };
  useEffect(() => {
    const g = estado.current;
    return () => pararTudo(g, true);
  }, []);

  const decorrido = () =>
    Math.min(
      Math.round((Date.now() - estado.current.inicio) / 1000),
      AUDIO_MAX_S,
    );
  async function comecar() {
    setErro(undefined);
    try {
      const fluxo = await navigator.mediaDevices.getUserMedia({ audio: true });
      const g = estado.current;
      g.cancelado = false;
      g.inicio = Date.now();
      g.r = gravar(fluxo, (f) => f && !g.cancelado && aoGravar(f, decorrido()));
      setSegundos(0);
      g.relogio = window.setInterval(() => {
        const s = decorrido();
        if (s >= AUDIO_MAX_S) encerrar(false);
        else setSegundos(s);
      }, 1000);
    } catch {
      setErro(
        "Não foi possível usar o microfone. Confira a permissão do navegador.",
      );
    }
  }
  return {
    segundos,
    erro,
    comecar,
    parar: () => encerrar(false),
    cancelar: () => encerrar(true),
  };
}

const relogioTexto = (s: number) =>
  `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;

function Gravando(p: {
  segundos: number;
  aoDescartar: () => void;
  aoParar: () => void;
}) {
  return (
    <div className="flex h-9 items-center gap-2 rounded-lg border border-destructive/40 px-2 text-xs">
      <span
        role="timer"
        aria-label="Tempo gravado"
        className="font-medium text-destructive tabular-nums"
      >
        {relogioTexto(p.segundos)}
      </span>
      <Button
        variante="fantasma"
        className="h-7 px-2 text-xs"
        onClick={p.aoDescartar}
      >
        Descartar
      </Button>
      <Button
        variante="contorno"
        className="h-7 px-2 text-xs"
        onClick={p.aoParar}
      >
        Parar e enviar
      </Button>
    </div>
  );
}

export function GravadorDeAudio(p: {
  desligado: boolean;
  // compacto: botão-ícone sem borda, dentro da caixa de escrever da pasta (spec 074)
  compacto?: boolean;
  aoComecar?: () => void;
  aoGravar: (arquivo: File, segundos: number) => void;
}) {
  const g = useGravador(p.aoGravar);
  if (g.segundos !== undefined) {
    return (
      <Gravando
        segundos={g.segundos}
        aoDescartar={g.cancelar}
        aoParar={g.parar}
      />
    );
  }
  return (
    <div className="flex flex-col items-end">
      <Button
        variante={p.compacto ? "fantasma" : "contorno"}
        aria-label="Gravar áudio"
        title="Gravar áudio"
        className={
          p.compacto
            ? "size-8 rounded-md p-0 text-muted-foreground"
            : "size-9 rounded-full p-0"
        }
        disabled={p.desligado}
        onClick={() => (p.aoComecar?.(), void g.comecar())}
      >
        <svg
          viewBox="0 0 24 24"
          className="size-4"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          aria-hidden
        >
          <rect x="9" y="2" width="6" height="12" rx="3" />
          <path d="M5 10a7 7 0 0 0 14 0M12 17v5" />
        </svg>
      </Button>
      {g.erro !== undefined && (
        <p role="alert" className="mt-1 text-xs text-destructive">
          {g.erro}
        </p>
      )}
    </div>
  );
}
