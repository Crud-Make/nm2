import { useRef, useState, type PointerEvent } from "react";

import { Button } from "../button";
import type { Valor } from "./respostas";

// o limite do contrato para cada arquivo do envio (x-limites: 10 MB)
const ARQUIVO_MAX = 10 * 1024 * 1024;

const tamanho = (bytes: number) =>
  `${(bytes / (1024 * 1024)).toLocaleString("pt-BR", { maximumFractionDigits: 1 })} MB`;

interface ArquivoProps {
  id: string;
  valor: Valor | undefined;
  aria: { "aria-invalid": boolean; "aria-describedby": string | undefined };
  aoMudar: (valor: Valor) => void;
}

export function CampoDeArquivo({ id, valor, aria, aoMudar }: ArquivoProps) {
  const [grande, setGrande] = useState(false);
  const escolher = (arquivo: File | undefined) => {
    const passou = arquivo !== undefined && arquivo.size > ARQUIVO_MAX;
    setGrande(passou);
    aoMudar(arquivo === undefined || passou ? "" : arquivo);
  };
  return (
    <div className="flex flex-col gap-1">
      <input
        id={id}
        type="file"
        className="text-sm file:mr-3 file:h-10 file:rounded-lg file:border file:border-input file:bg-card file:px-3"
        onChange={(e) => escolher(e.target.files?.[0])}
        {...aria}
      />
      {valor instanceof File && (
        <p className="text-[13px] text-muted-foreground tabular-nums">
          {valor.name} · {tamanho(valor.size)}
        </p>
      )}
      {grande && (
        <p role="alert" className="text-sm text-destructive">
          Arquivo maior que 10 MB. Escolha um arquivo menor.
        </p>
      )}
    </div>
  );
}

interface AssinaturaProps {
  id: string;
  assinada: boolean;
  aoMudar: (valor: Valor) => void;
}

function ponto(e: PointerEvent<HTMLCanvasElement>) {
  const tela = e.currentTarget;
  const caixa = tela.getBoundingClientRect();
  return {
    x: ((e.clientX - caixa.left) * tela.width) / (caixa.width || 1),
    y: ((e.clientY - caixa.top) * tela.height) / (caixa.height || 1),
  };
}

type Evento = PointerEvent<HTMLCanvasElement>;

// os traços do canvas; cada traço terminado vira o PNG da resposta
function useTracos(aoMudar: (valor: Valor) => void) {
  const desenhando = useRef(false);
  const comecar = (e: Evento) => {
    const ctx = e.currentTarget.getContext("2d");
    if (ctx === null) return;
    e.currentTarget.setPointerCapture(e.pointerId);
    desenhando.current = true;
    const { x, y } = ponto(e);
    Object.assign(ctx, { lineWidth: 3, lineCap: "round", lineJoin: "round", strokeStyle: "#111" });
    ctx.beginPath();
    ctx.moveTo(x, y);
  };
  const tracar = (e: Evento) => {
    const ctx = e.currentTarget.getContext("2d");
    if (!desenhando.current || ctx === null) return;
    const { x, y } = ponto(e);
    ctx.lineTo(x, y);
    ctx.stroke();
  };
  const terminar = (e: Evento) => {
    if (!desenhando.current) return;
    desenhando.current = false;
    e.currentTarget.toBlob((png) => {
      if (png !== null) aoMudar(new File([png], "assinatura.png", { type: "image/png" }));
    }, "image/png");
  };
  return {
    onPointerDown: comecar,
    onPointerMove: tracar,
    onPointerUp: terminar,
    onPointerLeave: terminar,
  };
}

// desenha com dedo ou mouse (eventos de ponteiro cobrem os dois)
export function CampoDeAssinatura({ id, assinada, aoMudar }: AssinaturaProps) {
  const tela = useRef<HTMLCanvasElement>(null);
  const tracos = useTracos(aoMudar);
  const limpar = () => {
    const t = tela.current;
    t?.getContext("2d")?.clearRect(0, 0, t.width, t.height);
    aoMudar("");
  };
  return (
    <div className="flex flex-col gap-2">
      <canvas
        id={id}
        ref={tela}
        width={600}
        height={200}
        aria-label="Área da assinatura"
        className="h-40 w-full touch-none rounded-lg border border-input bg-white"
        {...tracos}
      />
      <div className="flex items-center gap-2">
        <span className="flex-1 text-[13px] text-muted-foreground">
          {assinada ? "Assinatura feita" : "Assine com o dedo ou o mouse"}
        </span>
        <Button variante="fantasma" className="h-9" disabled={!assinada} onClick={limpar}>
          Limpar assinatura
        </Button>
      </div>
    </div>
  );
}
