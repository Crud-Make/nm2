import { useEffect, useState } from "react";

import { Button } from "@/ui/button";

import { BotaoDaCaixa } from "./botao-da-caixa";
import { IconeEnviar, IconeLixeira } from "./icones";
import type { useGravador } from "./use-gravador";

type Gravador = ReturnType<typeof useGravador>;

function relogio(ms: number): string {
  const segundos = Math.floor(ms / 1000);
  return `${Math.floor(segundos / 60)}:${String(segundos % 60).padStart(2, "0")}`;
}

function TempoCorrendo({ inicio }: { inicio: number }) {
  const [agora, setAgora] = useState(() => Date.now());
  useEffect(() => {
    const intervalo = window.setInterval(() => setAgora(Date.now()), 250);
    return () => window.clearInterval(intervalo);
  }, []);
  return (
    <span className="text-sm text-foreground tabular-nums" aria-live="off">
      {relogio(agora - inicio)}
    </span>
  );
}

// substitui a caixa enquanto grava ou mostra a prévia (spec 005, cenários 6 e 8)
export function BarraDoGravador({ gravador }: { gravador: Gravador }) {
  const { estado, encerrar, setEstado } = gravador;
  if (estado.fase === "gravando") {
    return (
      <div
        className="flex flex-1 items-center justify-end gap-3"
        aria-label="Gravando áudio"
      >
        <BotaoDaCaixa
          rotulo="Cancelar gravação"
          onClick={() => encerrar("descartar")}
        >
          <IconeLixeira />
        </BotaoDaCaixa>
        <span
          className="size-2.5 animate-pulse rounded-full bg-destructive"
          aria-hidden
        />
        <TempoCorrendo inicio={estado.inicio} />
        <BotaoDaCaixa rotulo="Enviar áudio" onClick={() => encerrar("enviar")}>
          <IconeEnviar />
        </BotaoDaCaixa>
      </div>
    );
  }
  if (estado.fase !== "previa") return null;
  const fechar = (mandar: boolean) => {
    URL.revokeObjectURL(estado.url);
    if (mandar) gravador.enviar(estado.arquivo);
    setEstado({ fase: "parado" });
  };
  return (
    <div
      className="flex flex-1 items-center justify-end gap-3"
      aria-label="Prévia do áudio"
    >
      <BotaoDaCaixa rotulo="Descartar áudio" onClick={() => fechar(false)}>
        <IconeLixeira />
      </BotaoDaCaixa>
      <audio controls src={estado.url} className="h-10 max-w-80 flex-1" />
      <BotaoDaCaixa rotulo="Enviar áudio" onClick={() => fechar(true)}>
        <IconeEnviar />
      </BotaoDaCaixa>
    </div>
  );
}

// o navegador só pergunta uma vez; negado, a pessoa libera pelo cadeado da barra de endereço
export function AvisoDoMicrofone({ aoFechar }: { aoFechar: () => void }) {
  return (
    <div
      role="alert"
      className="flex flex-1 items-center gap-3 text-sm text-texto-2"
    >
      <p className="flex-1">
        O navegador não liberou o microfone. Clique no cadeado ao lado do
        endereço do site, permita o microfone e tente de novo.
      </p>
      <Button variante="contorno" className="h-8" onClick={aoFechar}>
        Entendi
      </Button>
    </div>
  );
}
