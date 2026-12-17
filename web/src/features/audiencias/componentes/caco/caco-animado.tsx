import { useEffect, useState } from "react";

import type { ModoDoPreparo } from "../../api/preparo-ia";
import { useMenosMovimento } from "./movimento";
import "./caco.css";

// proporção da logo oficial (public/caco.webp, 480x158)
const PROPORCAO = 158 / 480;

// spec 081, item 3: a própria logo do Caco, sem selo redondo; animada só enquanto ele prepara
export function LogoDoCaco({
  animado = false,
  largura = 128,
}: {
  animado?: boolean;
  largura?: number;
}) {
  const parado = useMenosMovimento();
  const vivo = animado && !parado;
  return (
    <span className="caco-logo" data-animado={vivo ? "sim" : "nao"}>
      <span className="caco-logo-placa">
        <img
          src="/caco.webp"
          alt="Caco"
          width={largura}
          height={Math.round(largura * PROPORCAO)}
          draggable={false}
          className="block"
        />
        {vivo && <span aria-hidden="true" className="caco-logo-brilho" />}
      </span>
    </span>
  );
}

const FRASES: Record<ModoDoPreparo, string[]> = {
  resumo: ["Lendo o processo…", "Separando os pontos de atenção…", "Escrevendo o resumo…"],
  perguntas: ["Lendo o processo…", "Separando os pontos de atenção…", "Escrevendo as perguntas…"],
  livre: ["Lendo o processo…", "Entendendo o pedido…", "Escrevendo a resposta…"],
};

function useFrase(modo: ModoDoPreparo, parado: boolean) {
  const [i, setI] = useState(0);
  useEffect(() => {
    if (parado) return;
    const t = window.setInterval(() => setI((n) => Math.min(n + 1, FRASES[modo].length - 1)), 1800);
    return () => window.clearInterval(t);
  }, [modo, parado]);
  return FRASES[modo][i];
}

// estado "carregando" do Caco: a logo maior, viva, e a frase do que ele está fazendo agora
export function CacoPreparando({ modo }: { modo: ModoDoPreparo }) {
  const parado = useMenosMovimento();
  const frase = useFrase(modo, parado);
  return (
    <div
      role="status"
      aria-label="Caco preparando a audiência"
      className="flex flex-col items-center gap-4 rounded-md border border-(--caco-borda) bg-(--caco-fundo) px-4 py-8 text-center"
    >
      <LogoDoCaco animado largura={200} />
      <div className="space-y-1">
        <p className="text-sm font-semibold text-(--caco-titulo)">O Caco está preparando</p>
        <p key={frase} aria-live="polite" className="caco-frase text-sm text-(--caco-suave)">
          {frase}
        </p>
      </div>
    </div>
  );
}
